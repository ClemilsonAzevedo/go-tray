#requires -Version 5.1

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$RepositoryUrl = 'https://github.com/ClemilsonAzevedo/go-tray.git'
$ArchiveUrl = 'https://codeload.github.com/ClemilsonAzevedo/go-tray/zip/refs/heads/main'
$MinimumGoVersion = [version]'1.26.0'
$ApplicationName = 'Look News'
$ProcessEnvironmentNames = @('GOOS', 'GOARCH', 'CGO_ENABLED', 'CGO_LDFLAGS', 'CC', 'GOBIN', 'GIT_TERMINAL_PROMPT')
$OriginalProcessEnvironment = @{}
$TemporaryRoot = $null
$StageDirectory = $null
$KeepStageDirectory = $false

foreach ($name in $ProcessEnvironmentNames) {
	$OriginalProcessEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}

function Get-TargetArchitecture {
	$processor = $env:PROCESSOR_ARCHITEW6432
	if ([string]::IsNullOrWhiteSpace($processor)) {
		$processor = $env:PROCESSOR_ARCHITECTURE
	}
	if ([string]::IsNullOrWhiteSpace($processor)) {
		throw 'Não foi possível detectar a arquitetura deste computador.'
	}
	switch ($processor.ToUpperInvariant()) {
		'AMD64' { return 'amd64' }
		'ARM64' { return 'arm64' }
		default { throw "Arquitetura não suportada: '$processor'. O instalador oferece Windows x64 (AMD64) e ARM64." }
	}
}

function Get-GoVersion([string]$VersionOutput) {
	if ($VersionOutput -match '\bgo(?<version>\d+\.\d+(?:\.\d+)?)\b') {
		$versionText = $Matches['version']
	} else {
		throw "Não foi possível verificar a versão do Go. Instale Go $MinimumGoVersion ou posterior em https://go.dev/dl/."
	}
	if ($versionText.Split('.').Count -eq 2) {
		$versionText = "$versionText.0"
	}
	$goVersion = [version]$versionText
	if ($goVersion -lt $MinimumGoVersion) {
		throw "Go $goVersion encontrado; o projeto requer Go $MinimumGoVersion ou posterior. Atualize-o em https://go.dev/dl/."
	}
	return $goVersion
}

function Get-CompilerInstructions([string]$Architecture) {
	if ($Architecture -eq 'amd64') {
		return 'Instale o MSYS2, abra o terminal MINGW64, instale mingw-w64-x86_64-gcc e adicione C:\msys64\mingw64\bin ao PATH. Consulte https://docs.fyne.io/started/quick/.'
	}
	return 'Instale uma toolchain LLVM-MinGW para ARM64 (https://github.com/mstorsjo/llvm-mingw/releases), adicione a pasta bin ao PATH e defina CC para aarch64-w64-mingw32-clang.exe.'
}

function Find-CCompiler([string]$Architecture) {
	if (-not [string]::IsNullOrWhiteSpace($env:CC)) {
		$candidates = @($env:CC.Trim().Trim('"'))
	} elseif ($Architecture -eq 'amd64') {
		$candidates = @('x86_64-w64-mingw32-gcc', 'gcc')
	} else {
		$candidates = @('aarch64-w64-mingw32-gcc', 'aarch64-w64-mingw32-clang')
	}

	$compiler = $null
	foreach ($candidate in $candidates) {
		$compiler = Get-Command -Name $candidate -CommandType Application -ErrorAction SilentlyContinue
		if ($null -ne $compiler) {
			break
		}
	}
	if ($null -eq $compiler) {
		throw "Compilador C compatível com Windows/$Architecture não encontrado. $((Get-CompilerInstructions $Architecture))"
	}

	$machineOutput = & $compiler.Source -dumpmachine 2>$null
	if ($LASTEXITCODE -ne 0 -or $null -eq $machineOutput) {
		throw "Não foi possível verificar o alvo do compilador C '$($compiler.Source)'. $((Get-CompilerInstructions $Architecture))"
	}
	$machine = ($machineOutput | Select-Object -Last 1).ToString().Trim()
	$expectedMachine = if ($Architecture -eq 'amd64') { '^(x86_64|amd64).*(mingw|windows)' } else { '^(aarch64|arm64).*(mingw|windows)' }
	if ($machine -notmatch $expectedMachine) {
		throw "O compilador C '$($compiler.Source)' aponta para '$machine', não para Windows/$Architecture. $((Get-CompilerInstructions $Architecture))"
	}
	return $compiler.Source
}

function Get-PEArchitecture([string]$Path) {
	$stream = [System.IO.File]::OpenRead($Path)
	$reader = [System.IO.BinaryReader]::new($stream)
	try {
		if ($reader.ReadUInt16() -ne 0x5A4D) {
			throw "O arquivo gerado não tem cabeçalho PE válido: $Path"
		}
		$stream.Position = 0x3C
		$peOffset = $reader.ReadInt32()
		if ($peOffset -lt 0 -or $peOffset -gt ($stream.Length - 6)) {
			throw "O cabeçalho PE está fora do arquivo: $Path"
		}
		$stream.Position = $peOffset
		if ($reader.ReadUInt32() -ne 0x00004550) {
			throw "A assinatura PE do arquivo gerado é inválida: $Path"
		}
		switch ($reader.ReadUInt16()) {
			0x8664 { return 'amd64' }
			0xAA64 { return 'arm64' }
			default { throw "O executável foi gerado para uma arquitetura Windows não suportada: $Path" }
		}
	} finally {
		$reader.Dispose()
		$stream.Dispose()
	}
}

function Invoke-FynePackage([string]$FyneExecutable, [string]$SourceDirectory, [string]$IconPath) {
	Push-Location $SourceDirectory
	try {
		& $FyneExecutable package -os windows -icon $IconPath -release
		$packageExitCode = $LASTEXITCODE
	} finally {
		Pop-Location
	}
	if ($packageExitCode -ne 0) {
		throw 'A compilação do Fyne falhou. Nenhuma instalação existente foi alterada.'
	}
}

function Install-StagedApplication {
	param(
		[Parameter(Mandatory = $true)][string]$StagedExecutable,
		[Parameter(Mandatory = $true)][string]$DestinationExecutable,
		[Parameter(Mandatory = $true)][string]$StagedShortcut,
		[Parameter(Mandatory = $true)][string]$ShortcutPath,
		[Parameter(Mandatory = $true)][string]$BackupDirectory,
		[Parameter(Mandatory = $true)][string]$WorkingDirectory,
		[scriptblock]$StartApplication
	)
	$backupExecutable = Join-Path $BackupDirectory "Previous $ApplicationName.exe"
	$backupShortcut = Join-Path $BackupDirectory "Previous $ApplicationName.lnk"
	$executableBackedUp = $false
	$shortcutBackedUp = $false
	$executableInstallAttempted = $false
	$shortcutInstallAttempted = $false
	try {
		if (Test-Path -LiteralPath $DestinationExecutable -PathType Leaf) {
			Move-Item -LiteralPath $DestinationExecutable -Destination $backupExecutable
			$executableBackedUp = $true
		}
		if (Test-Path -LiteralPath $ShortcutPath -PathType Leaf) {
			Copy-Item -LiteralPath $ShortcutPath -Destination $backupShortcut
			$shortcutBackedUp = $true
			Remove-Item -LiteralPath $ShortcutPath -Force
		}

		$executableInstallAttempted = $true
		Move-Item -LiteralPath $StagedExecutable -Destination $DestinationExecutable
		$shortcutInstallAttempted = $true
		Copy-Item -LiteralPath $StagedShortcut -Destination $ShortcutPath
		if ($null -eq $StartApplication) {
			Start-Process -FilePath $DestinationExecutable -WorkingDirectory $WorkingDirectory | Out-Null
		} else {
			& $StartApplication $DestinationExecutable $WorkingDirectory
		}
	} catch {
		$installationFailure = $_
		$rollbackFailures = @()
		if ($shortcutInstallAttempted -and (Test-Path -LiteralPath $ShortcutPath)) {
			try { Remove-Item -LiteralPath $ShortcutPath -Force } catch { $rollbackFailures += $_.Exception.Message }
		}
		if ($shortcutBackedUp -and -not (Test-Path -LiteralPath $ShortcutPath)) {
			try { Copy-Item -LiteralPath $backupShortcut -Destination $ShortcutPath } catch { $rollbackFailures += $_.Exception.Message }
		}
		if ($executableInstallAttempted -and (Test-Path -LiteralPath $DestinationExecutable)) {
			try { Remove-Item -LiteralPath $DestinationExecutable -Force } catch { $rollbackFailures += $_.Exception.Message }
		}
		if ($executableBackedUp -and -not (Test-Path -LiteralPath $DestinationExecutable)) {
			try { Move-Item -LiteralPath $backupExecutable -Destination $DestinationExecutable } catch { $rollbackFailures += $_.Exception.Message }
		}
		if ($rollbackFailures.Count -gt 0) {
			$script:KeepStageDirectory = $true
			throw "A instalação falhou e a restauração automática encontrou erros: $($rollbackFailures -join '; '). A cópia anterior foi preservada em '$BackupDirectory'. Falha original: $($installationFailure.Exception.Message)"
		}
		throw $installationFailure
	}
}

function Get-Source([string]$GitExecutable, [string]$Destination, [string]$WorkingDirectory) {
	if (-not [string]::IsNullOrWhiteSpace($GitExecutable)) {
		$previousPromptSetting = $env:GIT_TERMINAL_PROMPT
		$cloneSucceeded = $false
		$env:GIT_TERMINAL_PROMPT = '0'
		try {
			Write-Host 'Obtendo o branch main com Git...'
			& $GitExecutable clone --depth 1 --branch main $RepositoryUrl $Destination
			$cloneSucceeded = $LASTEXITCODE -eq 0
		} catch {
			Write-Warning "A clonagem falhou: $($_.Exception.Message)"
		} finally {
			if ($null -eq $previousPromptSetting) {
				Remove-Item Env:GIT_TERMINAL_PROMPT -ErrorAction SilentlyContinue
			} else {
				$env:GIT_TERMINAL_PROMPT = $previousPromptSetting
			}
		}
		if ($cloneSucceeded) {
			return
		}
		Write-Warning 'Tentando baixar o código-fonte como arquivo ZIP.'
		if (Test-Path -LiteralPath $Destination) {
			Remove-Item -LiteralPath $Destination -Recurse -Force
		}
	}

	$archivePath = Join-Path $WorkingDirectory 'source.zip'
	$extractionDirectory = Join-Path $WorkingDirectory 'source-archive'
	Write-Host 'Baixando o código-fonte do branch main...'
	Invoke-WebRequest -Uri $ArchiveUrl -OutFile $archivePath -UseBasicParsing -TimeoutSec 120
	Expand-Archive -LiteralPath $archivePath -DestinationPath $extractionDirectory -Force
	$archiveRoot = Get-ChildItem -LiteralPath $extractionDirectory -Directory | Select-Object -First 1
	if ($null -eq $archiveRoot) {
		throw 'O arquivo baixado não contém a pasta do código-fonte.'
	}
	New-Item -ItemType Directory -Path $Destination -Force | Out-Null
	Get-ChildItem -LiteralPath $archiveRoot.FullName -Force | Copy-Item -Destination $Destination -Recurse -Force
}

function Restore-ProcessEnvironment {
	foreach ($name in $ProcessEnvironmentNames) {
		$value = $OriginalProcessEnvironment[$name]
		[Environment]::SetEnvironmentVariable($name, $value, 'Process')
	}
}

if ($MyInvocation.InvocationName -eq '.') {
	return
}

try {
	if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
		throw 'Este instalador funciona somente no Windows 10/11.'
	}
	if ([string]::IsNullOrWhiteSpace($env:LOCALAPPDATA) -or [string]::IsNullOrWhiteSpace($env:APPDATA)) {
		throw 'As pastas de perfil LOCALAPPDATA e APPDATA não estão disponíveis nesta sessão.'
	}

	$architecture = Get-TargetArchitecture
	$goCommand = Get-Command -Name 'go' -CommandType Application -ErrorAction SilentlyContinue
	if ($null -eq $goCommand) {
		throw "Go $MinimumGoVersion ou posterior não foi encontrado. Instale-o em https://go.dev/dl/ e abra um novo PowerShell."
	}
	$goVersionOutput = & $goCommand.Source version
	if ($LASTEXITCODE -ne 0) {
		throw "Não foi possível verificar a versão do Go. Instale Go $MinimumGoVersion ou posterior em https://go.dev/dl/."
	}
	$goVersion = Get-GoVersion $goVersionOutput
	$compilerPath = Find-CCompiler $architecture
	$gitCommand = Get-Command -Name 'git' -CommandType Application -ErrorAction SilentlyContinue
	$gitExecutable = if ($null -eq $gitCommand) { $null } else { $gitCommand.Source }

	Write-Host "Look News · instalador Windows ($architecture)"
	Write-Host "Go: $goVersionOutput"
	Write-Host "Compilador C: $compilerPath"

	$TemporaryRoot = Join-Path ([System.IO.Path]::GetTempPath()) "look-news-install-$([guid]::NewGuid().ToString('N'))"
	New-Item -ItemType Directory -Path $TemporaryRoot | Out-Null
	$sourceDirectory = Join-Path $TemporaryRoot 'source'
	Get-Source $gitExecutable $sourceDirectory $TemporaryRoot

	$appSourceDirectory = Join-Path $sourceDirectory 'cmd\look-news'
	$appConfiguration = Join-Path $appSourceDirectory 'FyneApp.toml'
	$windowsIcon = Join-Path $sourceDirectory 'internal\app\assets\windows-icon.png'
	if (-not (Test-Path -LiteralPath $appConfiguration -PathType Leaf)) {
		throw 'FyneApp.toml não foi encontrado no código-fonte obtido.'
	}
	if (-not (Test-Path -LiteralPath $windowsIcon -PathType Leaf)) {
		throw 'O ícone Windows não foi encontrado no código-fonte obtido.'
	}
	$configText = Get-Content -LiteralPath $appConfiguration -Raw
	if ($configText -match '(?m)^\s*Version\s*=\s*"(?<version>[^"]+)"') {
		$sourceVersion = $Matches['version']
	} else {
		throw 'Não foi possível ler a versão do app em FyneApp.toml.'
	}
	Write-Host "Versão do código-fonte: $sourceVersion"

	$toolDirectory = Join-Path $TemporaryRoot 'tools'
	New-Item -ItemType Directory -Path $toolDirectory | Out-Null
	[Environment]::SetEnvironmentVariable('GOBIN', $toolDirectory, 'Process')
	[Environment]::SetEnvironmentVariable('GOOS', 'windows', 'Process')
	[Environment]::SetEnvironmentVariable('GOARCH', $architecture, 'Process')
	[Environment]::SetEnvironmentVariable('CGO_ENABLED', '1', 'Process')
	$linkerFlags = $OriginalProcessEnvironment['CGO_LDFLAGS']
	if ([string]::IsNullOrWhiteSpace($linkerFlags)) {
		$linkerFlags = '-static'
	} else {
		$linkerFlags = "$linkerFlags -static"
	}
	[Environment]::SetEnvironmentVariable('CGO_LDFLAGS', $linkerFlags, 'Process')
	[Environment]::SetEnvironmentVariable('CC', $compilerPath, 'Process')
	Write-Host 'Preparando a CLI do Fyne em um diretório temporário...'
	& $goCommand.Source install fyne.io/tools/cmd/fyne@latest
	if ($LASTEXITCODE -ne 0) {
		throw 'Não foi possível preparar a CLI do Fyne. Verifique a conexão e a instalação do Go.'
	}
	$fyneExecutable = Join-Path $toolDirectory 'fyne.exe'
	if (-not (Test-Path -LiteralPath $fyneExecutable -PathType Leaf)) {
		throw 'A instalação da CLI do Fyne terminou sem gerar fyne.exe.'
	}

	Write-Host "Compilando o pacote Windows/$architecture..."
	Invoke-FynePackage -FyneExecutable $fyneExecutable -SourceDirectory $appSourceDirectory -IconPath $windowsIcon

	$builtExecutable = Join-Path $appSourceDirectory "$ApplicationName.exe"
	if (-not (Test-Path -LiteralPath $builtExecutable -PathType Leaf)) {
		throw "A compilação terminou sem gerar $ApplicationName.exe. Nenhuma instalação existente foi alterada."
	}
	$builtArchitecture = Get-PEArchitecture $builtExecutable
	if ($builtArchitecture -ne $architecture) {
		throw "O pacote foi compilado para Windows/$builtArchitecture, mas era esperado Windows/$architecture. Nenhuma instalação existente foi alterada."
	}

	$processName = [System.IO.Path]::GetFileNameWithoutExtension($builtExecutable)
	if (Get-Process -Name $processName -ErrorAction SilentlyContinue) {
		throw 'Feche o Look News antes de atualizar e execute o instalador novamente.'
	}

	$programsDirectory = Join-Path $env:LOCALAPPDATA 'Programs'
	$installDirectory = Join-Path $programsDirectory $ApplicationName
	$destinationExecutable = Join-Path $installDirectory "$ApplicationName.exe"
	$startMenuDirectory = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'
	$shortcutPath = Join-Path $startMenuDirectory "$ApplicationName.lnk"
	New-Item -ItemType Directory -Path $programsDirectory -Force | Out-Null
	New-Item -ItemType Directory -Path $installDirectory -Force | Out-Null
	New-Item -ItemType Directory -Path $startMenuDirectory -Force | Out-Null
	$StageDirectory = Join-Path $programsDirectory ".look-news-install-$([guid]::NewGuid().ToString('N'))"
	New-Item -ItemType Directory -Path $StageDirectory | Out-Null
	$stagedExecutable = Join-Path $StageDirectory "$ApplicationName.exe"
	$stagedShortcut = Join-Path $StageDirectory "$ApplicationName.lnk"
	$backupExecutable = Join-Path $StageDirectory "Previous $ApplicationName.exe"
	$backupShortcut = Join-Path $StageDirectory "Previous $ApplicationName.lnk"
	Copy-Item -LiteralPath $builtExecutable -Destination $stagedExecutable

	$shortcut = New-Object -ComObject WScript.Shell
	$shortcutFile = $shortcut.CreateShortcut($stagedShortcut)
	$shortcutFile.TargetPath = $destinationExecutable
	$shortcutFile.WorkingDirectory = $installDirectory
	$shortcutFile.IconLocation = "$destinationExecutable,0"
	$shortcutFile.Description = $ApplicationName
	$shortcutFile.Save()
	Install-StagedApplication -StagedExecutable $stagedExecutable -DestinationExecutable $destinationExecutable -StagedShortcut $stagedShortcut -ShortcutPath $shortcutPath -BackupDirectory $StageDirectory -WorkingDirectory $installDirectory

	Write-Host "Look News $sourceVersion instalado em $destinationExecutable."
	Write-Host "Atalho criado em $shortcutPath. Preferências e fontes existentes não foram alteradas."
} catch {
	Write-Host "Falha: $($_.Exception.Message)" -ForegroundColor Red
	exit 1
} finally {
	Restore-ProcessEnvironment
	if ($null -ne $TemporaryRoot -and (Test-Path -LiteralPath $TemporaryRoot)) {
		try { Remove-Item -LiteralPath $TemporaryRoot -Recurse -Force } catch { Write-Warning "Não foi possível remover os arquivos temporários em '$TemporaryRoot'." }
	}
	if ($null -ne $StageDirectory -and (Test-Path -LiteralPath $StageDirectory)) {
		if ($KeepStageDirectory) {
			Write-Warning "A cópia de recuperação foi preservada em '$StageDirectory'."
		} else {
			try { Remove-Item -LiteralPath $StageDirectory -Recurse -Force } catch { Write-Warning "Não foi possível remover a pasta temporária '$StageDirectory'." }
		}
	}
}
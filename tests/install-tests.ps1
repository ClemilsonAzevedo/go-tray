#requires -Version 5.1

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

. (Join-Path $PSScriptRoot '..\install.ps1')

function Assert-Equal([object]$Actual, [object]$Expected, [string]$Description) {
	if ($Actual -ne $Expected) {
		throw "$Description`: expected '$Expected', got '$Actual'."
	}
}

function Assert-Throws([scriptblock]$Action, [string]$ExpectedMessage) {
	$threw = $false
	try {
		& $Action
	} catch {
		$threw = $true
		if ($_.Exception.Message -notlike "*$ExpectedMessage*") {
			throw "Expected an error containing '$ExpectedMessage', got '$($_.Exception.Message)' instead."
		}
	}
	if (-not $threw) {
		throw "Expected an error containing '$ExpectedMessage', but no error was raised."
	}
}

function New-TestBackupDirectory([string]$Name) {
	$directory = Join-Path $testRoot $Name
	New-Item -ItemType Directory -Path $directory | Out-Null
	return $directory
}

function Restore-EnvironmentVariable([string]$Name, [string]$Value) {
	[Environment]::SetEnvironmentVariable($Name, $Value, 'Process')
}

function Write-PEFixture([string]$Path, [string]$Architecture) {
	$bytes = New-Object byte[] 70
	$bytes[0] = 0x4D
	$bytes[1] = 0x5A
	[Array]::Copy([BitConverter]::GetBytes([int]64), 0, $bytes, 0x3C, 4)
	[Array]::Copy([byte[]]@(0x50, 0x45, 0x00, 0x00), 0, $bytes, 64, 4)
	if ($Architecture -eq 'amd64') {
		$machine = [byte[]]@(0x64, 0x86)
	} else {
		$machine = [byte[]]@(0x64, 0xAA)
	}
	[Array]::Copy($machine, 0, $bytes, 68, 2)
	[System.IO.File]::WriteAllBytes($Path, $bytes)
}

$testRoot = Join-Path ([System.IO.Path]::GetTempPath()) "look-news-installer-tests-$([guid]::NewGuid().ToString('N'))"
New-Item -ItemType Directory -Path $testRoot | Out-Null
try {
	$goVersion = Get-GoVersion 'go1.27.5 windows/amd64'
	Assert-Equal $goVersion ([version]'1.27.5') 'Go version parsing'
	Assert-Throws { Get-GoVersion '' } 'Go'
	Assert-Throws { Get-GoVersion 'go1.25.0 windows/amd64' } '1.26.0'

	$originalProcessor = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Process')
	$originalWowProcessor = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITEW6432', 'Process')
	try {
		[Environment]::SetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'AMD64', 'Process')
		[Environment]::SetEnvironmentVariable('PROCESSOR_ARCHITEW6432', $null, 'Process')
		Assert-Equal (Get-TargetArchitecture) 'amd64' 'AMD64 architecture detection'
		[Environment]::SetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'ARM64', 'Process')
		Assert-Equal (Get-TargetArchitecture) 'arm64' 'ARM64 architecture detection'
		[Environment]::SetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'AMD64', 'Process')
		[Environment]::SetEnvironmentVariable('PROCESSOR_ARCHITEW6432', 'ARM64', 'Process')
		Assert-Equal (Get-TargetArchitecture) 'arm64' 'ARM64 detection from an emulated process'
		[Environment]::SetEnvironmentVariable('PROCESSOR_ARCHITECTURE', $null, 'Process')
		[Environment]::SetEnvironmentVariable('PROCESSOR_ARCHITEW6432', $null, 'Process')
		Assert-Throws { Get-TargetArchitecture } 'arquitetura'
	} finally {
		Restore-EnvironmentVariable 'PROCESSOR_ARCHITECTURE' $originalProcessor
		Restore-EnvironmentVariable 'PROCESSOR_ARCHITEW6432' $originalWowProcessor
	}

	$originalCC = [Environment]::GetEnvironmentVariable('CC', 'Process')
	try {
		$env:CC = 'look-news-compiler-that-does-not-exist'
		Assert-Throws { Find-CCompiler 'amd64' } 'Compilador C'
	} finally {
		Restore-EnvironmentVariable 'CC' $originalCC
	}

	foreach ($architecture in @('amd64', 'arm64')) {
		$fixture = Join-Path $testRoot "$architecture.exe"
		Write-PEFixture $fixture $architecture
		Assert-Equal (Get-PEArchitecture $fixture) $architecture "PE architecture detection for $architecture"
	}

	$projectDirectory = Join-Path $testRoot 'project'
	New-Item -ItemType Directory -Path $projectDirectory | Out-Null
	$installedExecutable = Join-Path $testRoot 'Look News.exe'
	$installedShortcut = Join-Path $testRoot 'Look News.lnk'
	$stagedExecutable = Join-Path $testRoot 'staged.exe'
	$stagedShortcut = Join-Path $testRoot 'staged.lnk'
	$backupDirectory = New-TestBackupDirectory 'backup-new'
	Set-Content -LiteralPath $stagedExecutable -Value 'new-executable' -NoNewline
	Set-Content -LiteralPath $stagedShortcut -Value 'new-shortcut' -NoNewline
	$startedApplication = $false
	$startApplication = { param($Path, $WorkingDirectory) $script:startedApplication = $true }
	Install-StagedApplication -StagedExecutable $stagedExecutable -DestinationExecutable $installedExecutable -StagedShortcut $stagedShortcut -ShortcutPath $installedShortcut -BackupDirectory $backupDirectory -WorkingDirectory $projectDirectory -StartApplication $startApplication
	Assert-Equal (Get-Content -LiteralPath $installedExecutable -Raw) 'new-executable' 'New installation executable'
	Assert-Equal (Get-Content -LiteralPath $installedShortcut -Raw) 'new-shortcut' 'New installation shortcut'
	Assert-Equal $startedApplication $true 'Application launch after new installation'

	Set-Content -LiteralPath $installedExecutable -Value 'old-executable' -NoNewline
	Set-Content -LiteralPath $installedShortcut -Value 'old-shortcut' -NoNewline
	Set-Content -LiteralPath $stagedExecutable -Value 'updated-executable' -NoNewline
	Set-Content -LiteralPath $stagedShortcut -Value 'updated-shortcut' -NoNewline
	$backupDirectory = New-TestBackupDirectory 'backup-update'
	Install-StagedApplication -StagedExecutable $stagedExecutable -DestinationExecutable $installedExecutable -StagedShortcut $stagedShortcut -ShortcutPath $installedShortcut -BackupDirectory $backupDirectory -WorkingDirectory $projectDirectory -StartApplication $startApplication
	Assert-Equal (Get-Content -LiteralPath $installedExecutable -Raw) 'updated-executable' 'Updated installation executable'
	Assert-Equal (Get-Content -LiteralPath $installedShortcut -Raw) 'updated-shortcut' 'Updated installation shortcut'

	Set-Content -LiteralPath $stagedExecutable -Value 'failed-executable' -NoNewline
	Set-Content -LiteralPath $stagedShortcut -Value 'failed-shortcut' -NoNewline
	$backupDirectory = New-TestBackupDirectory 'backup-rollback'
	$failToStart = { param($Path, $WorkingDirectory) throw 'simulated launch failure' }
	Assert-Throws {
		Install-StagedApplication -StagedExecutable $stagedExecutable -DestinationExecutable $installedExecutable -StagedShortcut $stagedShortcut -ShortcutPath $installedShortcut -BackupDirectory $backupDirectory -WorkingDirectory $projectDirectory -StartApplication $failToStart
	} 'simulated launch failure'
	Assert-Equal (Get-Content -LiteralPath $installedExecutable -Raw) 'updated-executable' 'Executable restoration after installation failure'
	Assert-Equal (Get-Content -LiteralPath $installedShortcut -Raw) 'updated-shortcut' 'Shortcut restoration after installation failure'

	if ([Environment]::OSVersion.Platform -eq [PlatformID]::Win32NT) {
		$failedFyne = Join-Path $testRoot 'fyne-fails.cmd'
		Set-Content -LiteralPath $failedFyne -Value "@echo off`r`nexit /b 23" -Encoding ASCII
	} else {
		$failedFyne = Join-Path $testRoot 'fyne-fails'
		Set-Content -LiteralPath $failedFyne -Value "#!/bin/sh`nexit 23" -Encoding ASCII
		$permissions = [System.IO.File]::GetUnixFileMode($failedFyne)
		[System.IO.File]::SetUnixFileMode($failedFyne, $permissions -bor [System.IO.UnixFileMode]::UserExecute)
	}
	Assert-Throws { Invoke-FynePackage -FyneExecutable $failedFyne -SourceDirectory $projectDirectory -IconPath $testRoot } 'falhou'
	Assert-Equal $LASTEXITCODE 23 'Expected Fyne package failure exit code'
	Assert-Equal (Get-Content -LiteralPath $installedExecutable -Raw) 'updated-executable' 'Installed executable after build failure'
	Assert-Equal (Get-Content -LiteralPath $installedShortcut -Raw) 'updated-shortcut' 'Installed shortcut after build failure'

	Write-Host 'PowerShell installer tests passed.'
} finally {
	Remove-Item -LiteralPath $testRoot -Recurse -Force
	$global:LASTEXITCODE = 0
}
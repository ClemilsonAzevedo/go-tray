package ui

import "fyne.io/fyne/v2"

const (
	designSpaceInset    float32 = 2
	designSpaceTiny             = 3
	designSpaceSmall            = 4
	designSpaceMedium           = 6
	designSpaceLarge            = 8
	designSpaceWide             = 10
	designSpaceRoomy            = 12
	designSpaceSection          = 14
	designSpacePage             = 16
	designSpaceSpacious         = 18
	designSpaceContent          = 24

	designRadiusChip     float32 = 7
	designRadiusControl          = 8
	designRadiusSelector         = 9
	designRadiusSurface          = 12
)

const (
	articleAccentColorName            fyne.ThemeColorName = "lookNewsArticleAccent"
	articleSummaryColorName           fyne.ThemeColorName = "lookNewsArticleSummary"
	articleMetadataSecondaryColorName fyne.ThemeColorName = "lookNewsMetadataSecondary"
	articleMetadataTertiaryColorName  fyne.ThemeColorName = "lookNewsMetadataTertiary"
	articleSeparatorColorName         fyne.ThemeColorName = "lookNewsArticleSeparator"
	statusMetadataColorName           fyne.ThemeColorName = "lookNewsStatusMetadata"
)

const (
	typographyScreenTitleSizeName      fyne.ThemeSizeName = "lookNewsScreenTitle"
	typographySettingsTitleSizeName    fyne.ThemeSizeName = "lookNewsSettingsTitle"
	typographySettingsHeadingSizeName  fyne.ThemeSizeName = "lookNewsSettingsHeading"
	typographySettingsRowSizeName      fyne.ThemeSizeName = "lookNewsSettingsRow"
	typographySettingsMetadataSizeName fyne.ThemeSizeName = "lookNewsSettingsMetadata"
	typographyArticleTitleSizeName     fyne.ThemeSizeName = "lookNewsArticleTitle"
	typographyArticleSummarySizeName   fyne.ThemeSizeName = "lookNewsArticleSummary"
	typographyArticleMetadataSizeName  fyne.ThemeSizeName = "lookNewsArticleMetadata"
	typographyMetadataSizeName         fyne.ThemeSizeName = "lookNewsTypographyMetadata"
	typographyStateSizeName            fyne.ThemeSizeName = "lookNewsTypographyState"
	designFontSizeDefault              float32            = 14
	designSizeInlineIcon               float32            = 22
	largerTextScale                    float32            = 1.2
	largestTextScale                   float32            = 1.4
)

type typographyRole struct {
	sizeName fyne.ThemeSizeName
	size     float32
	style    fyne.TextStyle
}

var (
	typographyScreenTitle      = typographyRole{sizeName: typographyScreenTitleSizeName, size: 17, style: fyne.TextStyle{Bold: true}}
	typographySettingsTitle    = typographyRole{sizeName: typographySettingsTitleSizeName, size: 20, style: fyne.TextStyle{Bold: true}}
	typographySettingsHeading  = typographyRole{sizeName: typographySettingsHeadingSizeName, size: 12}
	typographySettingsRow      = typographyRole{sizeName: typographySettingsRowSizeName, size: 14}
	typographySettingsMetadata = typographyRole{sizeName: typographySettingsMetadataSizeName, size: 13}
	typographyArticleTitle     = typographyRole{sizeName: typographyArticleTitleSizeName, size: 14, style: fyne.TextStyle{Bold: true}}
	typographyArticleSummary   = typographyRole{sizeName: typographyArticleSummarySizeName, size: 12}
	typographyArticleMetadata  = typographyRole{sizeName: typographyArticleMetadataSizeName, size: 10.5}
	typographyMetadata         = typographyRole{sizeName: typographyMetadataSizeName, size: 10.5}
	typographyState            = typographyRole{sizeName: typographyStateSizeName, size: 12}
)

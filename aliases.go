package anydoc

import "github.com/hosmelq/anydoc-go"

// Format is a document format anydoc converts.
type Format = anydoc.Format

// The formats anydoc converts. XLSX stands for every Excel workbook: .xlsx,
// .xlsm, .xlsb, and .xls.
const (
	CSV  = anydoc.CSV
	DOC  = anydoc.DOC
	DOCX = anydoc.DOCX
	EPUB = anydoc.EPUB
	ODP  = anydoc.ODP
	ODS  = anydoc.ODS
	ODT  = anydoc.ODT
	PDF  = anydoc.PDF
	PPT  = anydoc.PPT
	PPTX = anydoc.PPTX
	RTF  = anydoc.RTF
	XLSX = anydoc.XLSX
)

// Format detection from an extension.
var (
	// FormatFromExtension returns the format an extension names, matched
	// case-insensitively, with or without a leading dot.
	FormatFromExtension = anydoc.FormatFromExtension
	// FormatFromPath returns the format a path's extension names.
	FormatFromPath = anydoc.FormatFromPath
)

// The document model. See the core library's documentation for each type.
type (
	Anchor          = anydoc.Anchor
	Asset           = anydoc.Asset
	Block           = anydoc.Block
	Cell            = anydoc.Cell
	CellSlot        = anydoc.CellSlot
	Checkbox        = anydoc.Checkbox
	Code            = anydoc.Code
	Document        = anydoc.Document
	Heading         = anydoc.Heading
	Image           = anydoc.Image
	ImageSource     = anydoc.ImageSource
	ImageSourceKind = anydoc.ImageSourceKind
	Inline          = anydoc.Inline
	InlineMath      = anydoc.InlineMath
	LineBreak       = anydoc.LineBreak
	Link            = anydoc.Link
	LinkKind        = anydoc.LinkKind
	LinkTarget      = anydoc.LinkTarget
	List            = anydoc.List
	ListItem        = anydoc.ListItem
	Marker          = anydoc.Marker
	Math            = anydoc.Math
	Note            = anydoc.Note
	NoteKind        = anydoc.NoteKind
	NoteReference   = anydoc.NoteReference
	Paragraph       = anydoc.Paragraph
	Quote           = anydoc.Quote
	Rule            = anydoc.Rule
	Style           = anydoc.Style
	Table           = anydoc.Table
	TableKind       = anydoc.TableKind
	Text            = anydoc.Text
)

// The kinds and markers of the document model.
const (
	Endnote          = anydoc.Endnote
	Footnote         = anydoc.Footnote
	ImageAsset       = anydoc.ImageAsset
	ImageExternal    = anydoc.ImageExternal
	ImageUnavailable = anydoc.ImageUnavailable
	LinkAnchor       = anydoc.LinkAnchor
	LinkExternal     = anydoc.LinkExternal
	LinkRelative     = anydoc.LinkRelative
	MarkerBullet     = anydoc.MarkerBullet
	MarkerDecimal    = anydoc.MarkerDecimal
	MarkerLowerAlpha = anydoc.MarkerLowerAlpha
	MarkerLowerRoman = anydoc.MarkerLowerRoman
	MarkerUpperAlpha = anydoc.MarkerUpperAlpha
	MarkerUpperRoman = anydoc.MarkerUpperRoman
	TableData        = anydoc.TableData
	TableLayout      = anydoc.TableLayout
)

// ConvertError reports that anydoc couldn't convert a document. errors.Is
// matches it against the sentinel for its code, such as [ErrNeedsOCR], and
// errors.As finds it in the errors the package returns.
type ConvertError = anydoc.ConvertError

// Sentinels for each [ConvertError] code, for use with errors.Is.
var (
	ErrEncrypted     = anydoc.ErrEncrypted
	ErrIO            = anydoc.ErrIO
	ErrMalformed     = anydoc.ErrMalformed
	ErrMissingPart   = anydoc.ErrMissingPart
	ErrNeedsOCR      = anydoc.ErrNeedsOCR
	ErrResourceLimit = anydoc.ErrResourceLimit
	ErrUnsupported   = anydoc.ErrUnsupported
)

// OCRError reports that OCR with Firecrawl failed. Its Kind says why.
type OCRError = anydoc.OCRError

// OCRKind says why OCR with Firecrawl failed.
type OCRKind = anydoc.OCRKind

// The ways OCR with Firecrawl fails. See the core library's documentation
// for each kind.
const (
	OCRConnectionFailed = anydoc.OCRConnectionFailed
	OCRInvalidAPIKey    = anydoc.OCRInvalidAPIKey
	OCRMissingMarkdown  = anydoc.OCRMissingMarkdown
	OCROutOfCredits     = anydoc.OCROutOfCredits
	OCRRateLimited      = anydoc.OCRRateLimited
	OCRRejected         = anydoc.OCRRejected
	OCRRequestFailed    = anydoc.OCRRequestFailed
)

// ErrAborted means anydoc stopped mid-conversion: a bug inside anydoc or a
// document too large for memory. The next conversion runs normally.
var ErrAborted = anydoc.ErrAborted

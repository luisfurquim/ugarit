package epub30

import (
   "io"
   "errors"
   "regexp"
   "archive/zip"
   "golang.org/x/net/html"
   "github.com/luisfurquim/ugarit"
   "github.com/PuerkitoBio/goquery"
)

type FilterPath func(string) string
type FilterHTML func([]*html.Node) []int

type EPubOptions struct {
   Prop       []int
   TOCTitle     string
   TOC          ugarit.TOCRef
   TOCItemTitle string
   FilterPath   FilterPath
   Script       bool
   FilterHTML   FilterHTML
   Width			 int
   Height		 int
   MarginLeft   int
   MarginRight  int
   MarginTop    int
   MarginBottom int
}

type IndexOptions struct {
   IndexGenerator ugarit.IndexGenerator
   Id             string
   Prop           int
}

type TOCContent struct {
   ndx        int
   Title      string
   manifest   []Manifest
   index      TOC
   ref        string
   subSection ugarit.SectionStyle
}

type TOC []*TOCContent

// Book epub book
type Book struct {
   Package    Package `xml:"package"`
   cwd        string
   zfd        *zip.Writer
   fd         io.WriteCloser
   fid        int
   index      TOC
   subSection ugarit.SectionStyle
   RootFolder string
   ManifIndex map[string]string `xml:"-"`
   coverPath  string // set by AddCover; AddTOC uses it for the cover landmark
}

//Package content.opf
type Package struct {
   XMLName      struct{}   `xml:"package"`
   Version      string     `xml:"version,attr"`
   Langattr     string     `xml:"xml:lang,attr"`
   Xmlns        string     `xml:"xmlns,attr"`
   XmlnsDc      string     `xml:"xmlns:dc,attr"`
   XmlnsDcterms string     `xml:"xmlns:dcterms,attr"`
   Prefix       string     `xml:"prefix,attr"`
   UID          string     `xml:"unique-identifier,attr"`
   Metadata     Metadata   `xml:"metadata"`
   Manifest     []Manifest `xml:"manifest>item"`
   Spine        Spine      `xml:"spine"`
   Guide        Guide      `xml:"guide,omitempty"`
}

//Metadata metadata
type Metadata struct {
   Xmlns      string       `xml:"xmlns:dc,attr"`
   Title      []string     `xml:"dc:title"`
   Language   []string     `xml:"dc:language"`
   Identifier []Identifier `xml:"dc:identifier"`
   Creator    []Author     `xml:"dc:creator"`
   // Contributor: other people credited in the book (illustrator, cover
   // designer...). Give each an ID and refine it with a Metatag
   // {Refines: "#id", Property: "role", Scheme: "marc:relators", Data: "cov"}.
   Contributor []Author    `xml:"dc:contributor"`
   Publisher  []string     `xml:"dc:publisher"`
   Date       []Date       `xml:"dc:date"`
   Signature  *Signature   `xml:"link,omitempty"`
   Metatag    []Metatag    `xml:"meta"`
}

// Identifier
type Identifier struct {
   Data   string `xml:",chardata"`
   ID     string `xml:"id,attr,omitempty"`
   Scheme string `xml:"scheme,attr,omitempty"`
}

// Author
type Author struct {
   ID     string `xml:"id,attr,omitempty"` // target of Metatag.Refines (EPUB 3 roles)
   Role   string `xml:"role,attr,omitempty"`
   FileAs string `xml:"file-as,attr,omitempty"`
   Data   string `xml:",chardata"`
}

// Date
type Date struct {
   Event string `xml:"event,attr,omitempty"`
   Data  string `xml:",chardata"`
}

// Signature pathname
type Signature struct {
   Rel  string `xml:"rel,attr"`
   Href string `xml:"href,attr"`
}

// Metatag
type Metatag struct {
   Name     string `xml:"name,attr,omitempty"`
   Langattr string `xml:"xml:lang,attr,omitempty"`
   Refines  string `xml:"refines,attr,omitempty"` // "#id" of the element it describes
   Property string `xml:"property,attr,omitempty"`
   Scheme   string `xml:"scheme,attr,omitempty"`
   Content  string `xml:"content,attr,omitempty"`
   Data     string `xml:",chardata"`
}

//Manifest manifest
type Manifest struct {
   ID        string `xml:"id,attr,omitempty"`
   Href      string `xml:"href,attr"`
   MediaType string `xml:"media-type,attr"`
   //   MediaFallback string `xml:"media-fallback,attr"`
   Properties   string `xml:"properties,attr,omitempty"`
   MediaOverlay string `xml:"media-overlay,attr,omitempty"`
}

// Spine spine
type Spine struct {
   ID              string      `xml:"id,attr,omitempty"`
   Toc             string      `xml:"toc,attr,omitempty"`
   PageProgression string      `xml:"page-progression-direction,attr,omitempty"`
   Itemref         []SpineItem `xml:"itemref"`
}

// SpineItem spine item
type SpineItem struct {
   IDref      string `xml:"idref,attr"`
   ID         string `xml:"id,attr,omitempty"`
   Linear     string `xml:"linear,attr,omitempty"`
   Properties string `xml:"properties,attr,omitempty"`
}

type Guide struct {
   Reference []Reference `xml:"reference,omitempty"`
}

type Reference struct {
   Href  string `xml:"href,attr"`
   Type  string `xml:"type,attr,omitempty"`
   Title string `xml:"title,attr,omitempty"`
}

type IndexGenerator struct {
   doc  *goquery.Document
   curr *[]*html.Node
//   curr *html.Node
   id uint
   level int
}

type Store struct {
   w io.Writer
}

type Versioner struct{}

const (
   prop_Min int = iota

   Prop_Mathml          // mathml
   Prop_Scripted        // scripted
   Prop_Svg             // svg

   prop_Max
   Prop_RemoteResources // remote-resources
   prop_CoverImage // cover-image
   prop_Nav        // nav
)

var prop []string = []string{"", "mathml", "scripted", "svg", "", "remote-resources", "cover-image", "nav"}

var chfilter map[rune]rune

var ASCDigitDash *regexp.Regexp
var hasProto *regexp.Regexp

var ErrorMustAddItemToStartNewSection error = errors.New("Must add item to start new section")


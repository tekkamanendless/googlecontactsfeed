package googlecontactsfeed

import (
	"encoding/xml"
	"fmt"
	"time"
)

// QueryTimestamp is a timestamp that can be used in query parameters.
//
// This is used to format the timestamp in the RFC3339 format.
type QueryTimestamp time.Time

var _ (fmt.Stringer) = (*QueryTimestamp)(nil)

// String implements the fmt.Stringer interface.
func (t QueryTimestamp) String() string {
	return time.Time(t).Format(time.RFC3339)
}

// PresenceBool is a boolean that is only present if the value is true.
type PresenceBool bool

// MarshalXML implements the xml.Marshaler interface.
func (b PresenceBool) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if bool(b) {
		return e.EncodeElement(bool(b), start)
	}
	return nil
}

// UnmarshalXML implements the xml.Unmarshaler interface.
func (b *PresenceBool) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	*b = true
	return d.Skip()
}

// ErrorResponse is the error response from the Google Contacts API.
type ErrorResponse struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

// ContactFeed is the feed of contacts from the Google Contacts API.
type ContactFeed struct {
	XMLName     xml.Name  `xml:"http://www.w3.org/2005/Atom feed"`
	ID          string    `xml:"id"`
	Updated     time.Time `xml:"updated"`
	Category    Category  `xml:"category"`
	Title       string    `xml:"title"`
	Links       []Link    `xml:"link"`
	AuthorName  string    `xml:"author>name"`
	AuthorEmail string    `xml:"author>email"`
	Generator   struct {
		Version string `xml:"version,attr"`
		URI     string `xml:"uri,attr"`
		Value   string `xml:",chardata"`
	} `xml:"generator"`
	OpenSearchTotalResults int             `xml:"openSearch totalResults"`
	OpenSearchStartIndex   int             `xml:"openSearch startIndex"`
	OpenSearchItemsPerPage int             `xml:"openSearch itemsPerPage"`
	Entries                []GoogleContact `xml:"entry"`
}

// NextPageURL returns the next page URL for the feed.
//
// This URL can be used to get the next page of contacts.
func (f *ContactFeed) NextPageURL() string {
	for _, link := range f.Links {
		if link.Rel == "next" {
			return link.Href
		}
	}
	return ""
}

// GoogleContact is the contact from the Google Contacts API.
type GoogleContact struct {
	XMLName              xml.Name           `xml:"entry"`
	ID                   string             `xml:"id,omitempty"`
	Updated              *time.Time         `xml:"updated,omitempty"`
	Category             Category           `xml:"category"`
	Title                string             `xml:"title,omitempty"` // This is read-only.
	Links                []Link             `xml:"link"`
	Deleted              PresenceBool       `xml:"http://schemas.google.com/g/2005 deleted,omitempty"` // This will be set if "showdeleted" is true and the contact was deleted.
	Name                 GDName             `xml:"http://schemas.google.com/g/2005 name"`
	GDEmails             []GDEmail          `xml:"http://schemas.google.com/g/2005 email"`
	GDPhoneNumbers       []GDPhoneNumber    `xml:"http://schemas.google.com/g/2005 phoneNumber"`
	GDExtendedProperties []ExtendedProperty `xml:"http://schemas.google.com/g/2005 extendedProperty"`
}

// EditURL returns the edit URL for the contact.
//
// This URL can be used to update or delete the contact.
func (c *GoogleContact) EditURL() string {
	for _, link := range c.Links {
		if link.Rel == "edit" {
			return link.Href
		}
	}
	return ""
}

type Link struct {
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
	Href string `xml:"href,attr"`
}

type Category struct {
	Scheme string `xml:"id,attr"`
	Term   string `xml:"term,attr"`
}

type GDName struct {
	GivenName  string `xml:"http://schemas.google.com/g/2005 givenName"`
	FamilyName string `xml:"http://schemas.google.com/g/2005 familyName"`
	FullName   string `xml:"http://schemas.google.com/g/2005 fullName"`
}

type GDEmail struct {
	Rel         string `xml:"rel,attr"`
	Primary     bool   `xml:"primary,attr,omitempty"`
	Address     string `xml:"address,attr"`
	DisplayName string `xml:"displayName,attr,omitempty"`
}

type GDPhoneNumber struct {
	Rel     string `xml:"rel,attr"`
	Primary bool   `xml:"primary,attr,omitempty"`
	Value   string `xml:",chardata"`
}

type ExtendedProperty struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

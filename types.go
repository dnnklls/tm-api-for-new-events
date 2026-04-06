package main

// EventsResponse is the root response from GET .../events.json
type EventsResponse struct {
	Embedded *EmbeddedEvents `json:"_embedded,omitempty"`
	Links    *PageLinks      `json:"_links,omitempty"`
	Page     *PageInfo       `json:"page,omitempty"`
}

type EmbeddedEvents struct {
	Events []Event `json:"events"`
}

// Events returns the slice of events from the response, or nil if _embedded is missing.
func (r *EventsResponse) Events() []Event {
	if r.Embedded == nil {
		return nil
	}
	return r.Embedded.Events
}

type PageLinks struct {
	First *LinkHref `json:"first,omitempty"`
	Self  *LinkHref `json:"self,omitempty"`
	Next  *LinkHref `json:"next,omitempty"`
	Last  *LinkHref `json:"last,omitempty"`
}

type LinkHref struct {
	Href string `json:"href"`
}

type PageInfo struct {
	Size          int `json:"size"`
	TotalElements int `json:"totalElements"`
	TotalPages    int `json:"totalPages"`
	Number        int `json:"number"`
}

// Event is a single event from the API (with nested _embedded)
type Event struct {
	Name            string           `json:"name"`
	Type            string           `json:"type"`
	ID              string           `json:"id"`
	Test            bool             `json:"test"`
	URL             string           `json:"url"`
	Locale          string           `json:"locale"`
	Images          []Image          `json:"images,omitempty"`
	Sales           *Sales           `json:"sales,omitempty"`
	Dates           *EventDates      `json:"dates,omitempty"`
	Classifications []Classification `json:"classifications,omitempty"`
	NameOrigin      string           `json:"nameOrigin,omitempty"`
	EventLinks      *EventLinks      `json:"_links,omitempty"`
	EventEmbedded   *EventEmbedded   `json:"_embedded,omitempty"`
}

type Image struct {
	Ratio       string `json:"ratio,omitempty"`
	URL         string `json:"url"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Fallback    bool   `json:"fallback"`
	Attribution string `json:"attribution,omitempty"`
}

type Sales struct {
	Public   *SaleWindow  `json:"public,omitempty"`
	Presales []SaleWindow `json:"presales,omitempty"`
}

type SaleWindow struct {
	StartDateTime string `json:"startDateTime"`
	StartTBD      bool   `json:"startTBD"`
	StartTBA      bool   `json:"startTBA"`
	EndDateTime   string `json:"endDateTime"`
}

type EventDates struct {
	Start            *DateStart  `json:"start,omitempty"`
	Timezone         string      `json:"timezone"`
	Status           *DateStatus `json:"status,omitempty"`
	SpanMultipleDays bool        `json:"spanMultipleDays"`
}

type DateStart struct {
	LocalDate      string `json:"localDate"`
	LocalTime      string `json:"localTime"`
	DateTime       string `json:"dateTime"`
	DateTBD        bool   `json:"dateTBD"`
	DateTBA        bool   `json:"dateTBA"`
	TimeTBA        bool   `json:"timeTBA"`
	NoSpecificTime bool   `json:"noSpecificTime"`
}

type DateStatus struct {
	Code string `json:"code"`
}

type Classification struct {
	Primary  bool    `json:"primary"`
	Segment  *IdName `json:"segment,omitempty"`
	Genre    *IdName `json:"genre,omitempty"`
	SubGenre *IdName `json:"subGenre,omitempty"`
	Type     *IdName `json:"type,omitempty"`
	SubType  *IdName `json:"subType,omitempty"`
	Family   bool    `json:"family"`
}

type IdName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type EventLinks struct {
	Self        *LinkHref  `json:"self,omitempty"`
	Attractions []LinkHref `json:"attractions,omitempty"`
	Venues      []LinkHref `json:"venues,omitempty"`
}

type EventEmbedded struct {
	Venues      []Venue      `json:"venues,omitempty"`
	Attractions []Attraction `json:"attractions,omitempty"`
}

type Venue struct {
	Name           string                 `json:"name"`
	Type           string                 `json:"type"`
	ID             string                 `json:"id"`
	Test           bool                   `json:"test"`
	Locale         string                 `json:"locale"`
	Timezone       string                 `json:"timezone"`
	City           *IdName                `json:"city,omitempty"`
	Country        *Country               `json:"country,omitempty"`
	UpcomingEvents map[string]interface{} `json:"upcomingEvents,omitempty"`
	Links          *VenueLinks            `json:"_links,omitempty"`
}

type Country struct {
	Name        string `json:"name"`
	CountryCode string `json:"countryCode"`
}

type VenueLinks struct {
	Self *LinkHref `json:"self,omitempty"`
}

type Attraction struct {
	Name            string                 `json:"name"`
	Type            string                 `json:"type"`
	ID              string                 `json:"id"`
	Test            bool                   `json:"test"`
	URL             string                 `json:"url,omitempty"`
	Locale          string                 `json:"locale"`
	Images          []Image                `json:"images,omitempty"`
	Classifications []Classification       `json:"classifications,omitempty"`
	ExternalLinks   map[string]interface{} `json:"externalLinks,omitempty"`
	UpcomingEvents  map[string]interface{} `json:"upcomingEvents,omitempty"`
	Links           *VenueLinks            `json:"_links,omitempty"`
}

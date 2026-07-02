package domain

import "time"

// TokenResponse is what Strava returns from the OAuth token endpoint
// (both the initial authorization-code exchange and refresh).
// The initial exchange also embeds the authenticated athlete.
type TokenResponse struct {
	TokenType    string   `json:"token_type"`
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	ExpiresAt    int64    `json:"expires_at"` // unix seconds
	ExpiresIn    int64    `json:"expires_in"` // seconds until expiry
	Athlete      *Athlete `json:"athlete,omitempty"`
}

// ExpiresAtTime returns the access-token expiry as a time.Time.
func (t TokenResponse) ExpiresAtTime() time.Time {
	return time.Unix(t.ExpiresAt, 0)
}

// Athlete is the Strava user (summary representation).
type Athlete struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	City      string `json:"city"`
	State     string `json:"state"`
	Country   string `json:"country"`
	Sex       string `json:"sex"`
	Profile   string `json:"profile"` // avatar URL
}

// Activity is the summary representation returned by the activity list endpoint.
type Activity struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Distance           float64   `json:"distance"`             // meters
	MovingTime         int       `json:"moving_time"`          // seconds
	ElapsedTime        int       `json:"elapsed_time"`         // seconds
	TotalElevationGain float64   `json:"total_elevation_gain"` // meters
	Type               string    `json:"type"`                 // legacy, e.g. "Run"
	SportType          string    `json:"sport_type"`           // e.g. "Run", "TrailRun", "VirtualRun"
	StartDate          time.Time `json:"start_date"`
	StartDateLocal     time.Time `json:"start_date_local"`
	Timezone           string    `json:"timezone"`
	AverageSpeed       float64   `json:"average_speed"` // meters/second
	MaxSpeed           float64   `json:"max_speed"`     // meters/second
	AverageHeartrate   float64   `json:"average_heartrate"`
	MaxHeartrate       float64   `json:"max_heartrate"`
}

// DetailedActivity is the full representation returned by the get-activity-by-id
// endpoint. It embeds the summary fields and adds detail-only fields.
type DetailedActivity struct {
	Activity
	Description  string  `json:"description"`
	Calories     float64 `json:"calories"`
	DeviceName   string  `json:"device_name"`
	Gear         *Gear   `json:"gear"`
	Splits       []Split `json:"splits_metric"`
	Laps         []Lap   `json:"laps"`
	AverageWatts float64 `json:"average_watts"`
	Kilojoules   float64 `json:"kilojoules"`
}

// Gear is the equipment (e.g. shoes) attached to an activity.
type Gear struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Distance float64 `json:"distance"` // meters
}

// Split is a per-kilometer split of a running activity.
type Split struct {
	Distance      float64 `json:"distance"`     // meters
	ElapsedTime   int     `json:"elapsed_time"` // seconds
	MovingTime    int     `json:"moving_time"`  // seconds
	ElevationDiff float64 `json:"elevation_difference"`
	AverageSpeed  float64 `json:"average_speed"` // meters/second
	Split         int     `json:"split"`
}

// Lap is a single lap within an activity.
type Lap struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Distance     float64 `json:"distance"`
	ElapsedTime  int     `json:"elapsed_time"`
	MovingTime   int     `json:"moving_time"`
	AverageSpeed float64 `json:"average_speed"`
	LapIndex     int     `json:"lap_index"`
}

// RunningSportTypes are the Strava sport_type values that count as running
// (covers road, treadmill/indoor, track, and trail runs — Strava maps them all
// onto these three sport types).
var RunningSportTypes = map[string]bool{
	"Run":        true, // road, track, and indoor/treadmill runs
	"TrailRun":   true, // trail runs
	"VirtualRun": true, // virtual/indoor app runs
}

// IsRunning reports whether the activity is a running activity.
func (a Activity) IsRunning() bool {
	return RunningSportTypes[a.SportType] || RunningSportTypes[a.Type]
}

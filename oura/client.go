package oura

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	BaseURL = "https://api.ouraring.com/v2/usercollection"
)

type Client struct {
	apiToken   string
	httpClient *http.Client
}

type DailyActivity struct {
	ID                      string  `json:"id"`
	Class5Min               *string `json:"class_5_min"`
	Score                   *int    `json:"score"`
	ActiveCalories          int     `json:"active_calories"`
	AverageMETMinutes       float64 `json:"average_met_minutes"`
	ContributorsMeetDailyTargets *int    `json:"contributors_meet_daily_targets"`
	ContributorsMoveEveryHour    *int    `json:"contributors_move_every_hour"`
	ContributorsRecoveryTime     *int    `json:"contributors_recovery_time"`
	ContributorsStayActive       *int    `json:"contributors_stay_active"`
	EquivalentWalkingDistance    int     `json:"equivalent_walking_distance"`
	HighActivityMETMinutes       int     `json:"high_activity_met_minutes"`
	HighActivityTime             int     `json:"high_activity_time"`
	InactivityAlerts             int     `json:"inactivity_alerts"`
	LowActivityMETMinutes        int     `json:"low_activity_met_minutes"`
	LowActivityTime              int     `json:"low_activity_time"`
	MediumActivityMETMinutes     int     `json:"medium_activity_met_minutes"`
	MediumActivityTime           int     `json:"medium_activity_time"`
	Met                          struct {
		Interval int       `json:"interval"`
		Items    []float64 `json:"items"`
		Timestamp time.Time `json:"timestamp"`
	} `json:"met"`
	MetersToCover               int       `json:"meters_to_target"`
	NonWearTime                 int       `json:"non_wear_time"`
	RestingTime                 int       `json:"resting_time"`
	SedentaryMETMinutes         int       `json:"sedentary_met_minutes"`
	SedentaryTime               int       `json:"sedentary_time"`
	Steps                       int       `json:"steps"`
	TargetCalories              int       `json:"target_calories"`
	TargetMeters                int       `json:"target_meters"`
	TotalCalories               int       `json:"total_calories"`
	Day                         string    `json:"day"`
	Timestamp                   time.Time `json:"timestamp"`
}

type Sleep struct {
	ID                      string    `json:"id"`
	AverageBreath           float64   `json:"average_breath"`
	AverageHeartRate        float64   `json:"average_heart_rate"`
	AverageHRV              int       `json:"average_hrv"`
	AwakeTime               int       `json:"awake_time"`
	BedtimeEnd              time.Time `json:"bedtime_end"`
	BedtimeStart            time.Time `json:"bedtime_start"`
	Day                     string    `json:"day"`
	DeepSleepDuration       int       `json:"deep_sleep_duration"`
	Efficiency              int       `json:"efficiency"`
	Latency                 int       `json:"latency"`
	LightSleepDuration      int       `json:"light_sleep_duration"`
	LowBatteryAlert         bool      `json:"low_battery_alert"`
	LowestHeartRate         int       `json:"lowest_heart_rate"`
	Movement30Sec           *string   `json:"movement_30_sec"`
	Period                  int       `json:"period"`
	ReadinessScore          *int      `json:"readiness_score"`
	ReadinessScoreDelta     *int      `json:"readiness_score_delta"`
	REMSleepDuration        int       `json:"rem_sleep_duration"`
	RestlessPeriods         int       `json:"restless_periods"`
	SleepPhase5Min          *string   `json:"sleep_phase_5_min"`
	SleepScoreDelta         *int      `json:"sleep_score_delta"`
	TimeInBed               int       `json:"time_in_bed"`
	TotalSleepDuration      int       `json:"total_sleep_duration"`
	Type                    string    `json:"type"`
}

type HeartRate struct {
	BPM       int       `json:"bpm"`
	Source    string    `json:"source"`
	Timestamp time.Time `json:"timestamp"`
}

type DailyActivityResponse struct {
	Data     []DailyActivity `json:"data"`
	NextToken *string        `json:"next_token"`
}

type SleepResponse struct {
	Data     []Sleep `json:"data"`
	NextToken *string `json:"next_token"`
}

type HeartRateResponse struct {
	Data     []HeartRate `json:"data"`
	NextToken *string     `json:"next_token"`
}

func NewClient(apiToken string) *Client {
	return &Client{
		apiToken: apiToken,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) doRequest(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

func (c *Client) GetDailyActivity(startDate, endDate string) ([]DailyActivity, error) {
	url := fmt.Sprintf("%s/daily_activity?start_date=%s&end_date=%s", BaseURL, startDate, endDate)

	body, err := c.doRequest(url)
	if err != nil {
		return nil, err
	}

	var response DailyActivityResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	return response.Data, nil
}

func (c *Client) GetSleep(startDate, endDate string) ([]Sleep, error) {
	url := fmt.Sprintf("%s/sleep?start_date=%s&end_date=%s", BaseURL, startDate, endDate)

	body, err := c.doRequest(url)
	if err != nil {
		return nil, err
	}

	var response SleepResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	return response.Data, nil
}

func (c *Client) GetHeartRate(startDate, endDate string) ([]HeartRate, error) {
	url := fmt.Sprintf("%s/heartrate?start_date=%s&end_date=%s", BaseURL, startDate, endDate)

	body, err := c.doRequest(url)
	if err != nil {
		return nil, err
	}

	var response HeartRateResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	return response.Data, nil
}

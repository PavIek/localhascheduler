package internal

import (
	"encoding/json"
	"time"
)

type ScheduleType string

const (
	ScheduleTypeCron     ScheduleType = "cron"
	ScheduleTypeAtTimes  ScheduleType = "at_times"
	ScheduleTypeDuration ScheduleType = "duration"
)

type Schedule struct {
	ID                 string             `json:"id" bson:"_id"`
	Name               string             `json:"name" bson:"name"`
	Type               ScheduleType       `json:"type" bson:"type"`
	ScheduleDefinition ScheduleDefinition `json:"definition" bson:"definition"`
}

type ScheduleDefinition struct {
	CronExpression string         `json:"cron_expression,omitempty" bson:"cron_expression,omitempty"`
	Times          []time.Time    `json:"times,omitempty" bson:"times,omitempty"`
	Interval       StringDuration `json:"interval,omitempty" bson:"interval,omitempty"`
}

type StringDuration time.Duration

func (sd StringDuration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(sd).String())
}

func (sd *StringDuration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*sd = StringDuration(d)
	return nil
}

type MyStruct struct {
	Duration StringDuration `json:"duration"`
}

type ChangeEvent[T any] struct {
	Operation Operation
	ID        string
	Data      *T
}

type Operation string

const (
	Insert Operation = "insert"
	Update Operation = "update"
	Delete Operation = "delete"
)

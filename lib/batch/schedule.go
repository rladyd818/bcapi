package batch

import (
	"bcapi/lib/utility"
	"context"
	"errors"
	"github.com/go-redis/redis"
	"strconv"
	"strings"
	"time"
)

const watchPeriod = 1 * time.Second

var errNotFound = errors.New("not found")

const (
	modeDaily = iota
	modeWeekly
	modeMonthly
)

type scheduleRecord struct {
	ScheduleTime time.Time `json:"schedule_time"`
	LaunchTime   time.Time `json:"launch_time"`
	Status       string    `json:"status"` // waiting, running
}

type Schedule struct {
	batch *Batch
	work  *Work

	ctx    context.Context
	cancel context.CancelFunc

	record       scheduleRecord
	nextScheTime time.Time
	mode         int

	sf  SetWorkFunc
	tag string

	stop chan bool
}

func NewSchedule(batch *Batch, mode string, at string, sf SetWorkFunc, tag string) (*Schedule, error) {
	if batch == nil || sf == nil {
		return nil, errors.New("wrong parameter(s)")
	}

	s := Schedule{batch: batch, sf: sf, tag: tag}

	var err error
	var dur time.Duration
	var day2comp int
	mode = strings.ToLower(mode)
	at = strings.ToLower(at)

	if strings.Compare(mode, "sunday") == 0 {
		mode = "weekly"
		day2comp = int(time.Sunday)
	} else if strings.Compare(mode, "monday") == 0 {
		mode = "weekly"
		day2comp = int(time.Monday)
	} else if strings.Compare(mode, "tuesday") == 0 {
		mode = "weekly"
		day2comp = int(time.Tuesday)
	} else if strings.Compare(mode, "wednesday") == 0 {
		mode = "weekly"
		day2comp = int(time.Wednesday)
	} else if strings.Compare(mode, "thursday") == 0 {
		mode = "weekly"
		day2comp = int(time.Thursday)
	} else if strings.Compare(mode, "friday") == 0 {
		mode = "weekly"
		day2comp = int(time.Friday)
	} else if strings.Compare(mode, "saturday") == 0 {
		mode = "weekly"
		day2comp = int(time.Saturday)
	}

	if strings.Compare(mode, "monthly") == 0 {
		idx := strings.Index(at, "d")
		if idx < 0 {
			return nil, errors.New("wrong parameter - day('d') info missed")
		}

		if day2comp, err = strconv.Atoi(at[:idx]); err == nil {
			if day2comp < 1 || day2comp > 28 {
				return nil, errors.New("wrong parameter - day('d') should be between 1 and 28")
			}

			at = at[idx+1:]
		} else {
			return nil, err
		}
	}

	dur, err = time.ParseDuration(at)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	switch mode {
	case "daily":
		s.mode = modeDaily
		s.nextScheTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Add(dur)
		if now.After(s.nextScheTime) {
			s.nextScheTime = s.nextScheTime.AddDate(0, 0, 1)
		}

	case "weekly":
		s.mode = modeWeekly
		s.nextScheTime = time.Date(now.Year(), now.Month(), now.Day()-int(now.Weekday())+day2comp, 0, 0, 0, 0, now.Location()).Add(dur)
		if now.After(s.nextScheTime) {
			s.nextScheTime = s.nextScheTime.AddDate(0, 0, 7)
		}

	case "monthly":
		s.mode = modeMonthly
		s.nextScheTime = time.Date(now.Year(), now.Month(), day2comp, 0, 0, 0, 0, now.Location()).Add(dur)
		if now.After(s.nextScheTime) {
			s.nextScheTime = s.nextScheTime.AddDate(0, 2, 0)
		}

	default:
		return nil, errors.New("wrong parameter - unknown mode")
	}

	err = readRecord(tag, &s.record)
	if err == nil {
		if s.record.ScheduleTime.Before(s.nextScheTime) {
			s.nextScheTime = s.record.ScheduleTime
		}
	} else if err == errNotFound {
		s.record.ScheduleTime = s.nextScheTime
		s.record.Status = "waiting"
		err = writeRecord(tag, &s.record)
		if err != nil {
			return nil, err
		}
	} else {
		return nil, err
	}

	s.stop = make(chan bool, 1)

	logtf("Schedule (%p) created!", &s)

	return &s, nil
}

func (s *Schedule) Run() error {
	if s.batch == nil || s.batch.ctx == nil {
		return errors.New("parent batch is not running")
	}

	s.ctx, s.cancel = context.WithCancel(s.batch.ctx)

	go s.loop()

	return nil
}
func (s *Schedule) loop() {
	launchTimer := time.NewTimer(s.nextScheTime.Sub(time.Now()))
	checkTimer := time.NewTimer(time.Hour)
	checkTimer.Stop()

loop:
	for {
		select {
		case <-launchTimer.C:
			// make a launch record
			s.record.LaunchTime = time.Now()
			s.record.Status = "running"
			if err := writeRecord(s.tag, &s.record); err != nil {
				logef("Failed to make a launch record in Schedule(%p,%s)", s, s.tag)
			}

			if s.workLauncher() == nil {
				checkTimer.Reset(watchPeriod)
			} else {
				// retry in 5 min
				launchTimer.Reset(5 * time.Minute)
			}

		case <-checkTimer.C:
			if s.work.GetState() == StateDone {
				if s.setNextScheduleTime() == nil {
					s.work = nil
					launchTimer.Reset(s.nextScheTime.Sub(time.Now()))
				} else {
					checkTimer.Reset(watchPeriod)
				}
			} else {
				checkTimer.Reset(watchPeriod)
			}

		case <-s.ctx.Done():
			logt("Received s.ctx.Done (Parent batch context seems canceled)")
			break loop

		case <-s.stop:
			break loop
		}
	}

	launchTimer.Stop()
	checkTimer.Stop()

	s.cancel()
}

func (s *Schedule) Stop() error {
	logtf("  Stopping schedule(%p,%s)...", s, s.tag)
	s.stop <- false

	return nil
}

func (s *Schedule) workLauncher() error {
	// set period end time
	s.batch.Use(s.tag+"_ScheTime", s.nextScheTime)

	w, err := s.sf(s.batch, s.tag)
	if err != nil {
		logef("Failed to launch work in schedule(%p, %s)", s, s.tag)
		return err
	}

	s.work = w

	return w.Run()
}

func (s *Schedule) setNextScheduleTime() error {
	switch s.mode {
	case modeDaily:
		s.record.ScheduleTime = s.nextScheTime.AddDate(0, 0, 1)

	case modeWeekly:
		s.record.ScheduleTime = s.nextScheTime.AddDate(0, 0, 7)

	case modeMonthly:
		s.record.ScheduleTime = s.nextScheTime.AddDate(0, 1, 0)
	}

	s.record.Status = "waiting"

	if err := writeRecord(s.tag, &s.record); err == nil {
		s.nextScheTime = s.record.ScheduleTime
		return nil
	} else {
		return err
	}
}

func (s *Schedule) GetState() int {
	if s.work != nil {
		return s.work.GetState()
	} else {
		return StateInited
	}
}

func (s *Schedule) Report() {
	if s.work != nil {
		logif("- Schedule(%p,%s)-WORK(%p,%s)", s, s.tag, s.work, s.work.tag)
		s.work.Report()
		return
	} else {
		logif("- Schedule(%p,%s) - stopped/inited status", s, s.tag)
	}
}

// implement record function here!
// current implementation is using redis
const scheduleRedisKeyPrefix = "ScheduleWork_"

func readRecord(tag string, dst interface{}) (err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			*err = errors.New("panic recovered in readRedisKey func")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		return errors.New("failed to init redis")
	}

	err = rClient.GetKey(scheduleRedisKeyPrefix+tag, dst)
	if err == redis.Nil {
		return errNotFound
	} else {
		return err
	}
}

func writeRecord(tag string, src interface{}) (err error) {
	defer func(err *error) {
		if r := recover(); r != nil {
			*err = errors.New("panic recovered in writeRedisKey func")
		}
	}(&err)

	rClient := utility.RedisInit()
	if rClient == nil {
		return errors.New("failed to init redis")
	}

	err = rClient.SetKey(scheduleRedisKeyPrefix+tag, src, 0)
	return err
}

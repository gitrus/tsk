package entity

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Each code repository is named after its executor. The tester owns a
// separate repository and does not submit code on this task.
type Team struct {
	Coordinator string            `json:"coordinator"`
	Tester      string            `json:"tester"`
	Repos       map[string]string `json:"repos"`
	Revision    int               `json:"revision"`
}

type Evidence struct {
	Result       string            `json:"result"`
	Tester       string            `json:"tester"`
	Tested       map[string]string `json:"tested"`
	Suite        string            `json:"suite"`
	Report       string            `json:"report"`
	TeamRevision int               `json:"team_revision"`
	RecordedAt   time.Time         `json:"recorded_at"`
}

type Verification struct {
	Team
	Latest *Evidence `json:"latest,omitempty"`
	State  string    `json:"state"`
}

var fullCommit = regexp.MustCompile("^[0-9a-f]{40}([0-9a-f]{24})?$")

func ValidCommit(s string) bool { return fullCommit.MatchString(s) && strings.Trim(s, "0") != "" }

func (t Team) Validate() error {
	if _, ok := t.Repos[t.Coordinator]; !ok || t.Coordinator == "" {
		return errors.New("coordinator must own a code repository")
	}
	if _, ok := t.Repos[t.Tester]; ok || t.Tester == "" {
		return errors.New("tester must be independent of code owners")
	}
	return nil
}

func (t Team) Check(e Evidence) error {
	if e.Tester != t.Tester {
		return fmt.Errorf("only %s can record test evidence", t.Tester)
	}
	if e.Result != "pass" && e.Result != "fail" {
		return errors.New("result must be pass or fail")
	}
	if !ValidCommit(e.Suite) || strings.TrimSpace(e.Report) == "" {
		return errors.New("provide a full test suite commit ID and a report reference")
	}
	for _, repo := range slices.Sorted(maps.Keys(t.Repos)) {
		sha := t.Repos[repo]
		if !ValidCommit(sha) {
			return fmt.Errorf("missing submission from %s", repo)
		}
		if sha != e.Tested[repo] {
			return fmt.Errorf("tested revision for %s does not match %s", repo, sha)
		}
	}
	if len(e.Tested) != len(t.Repos) {
		return errors.New("unexpected repository in test report")
	}
	if e.TeamRevision != t.Revision {
		return errors.New("submissions changed since verification")
	}
	return nil
}

func (v Verification) CanClose() error {
	if v.Latest == nil {
		return errors.New("no test evidence recorded")
	}
	if err := v.Check(*v.Latest); err != nil {
		return err
	}
	if v.Latest.Result != "pass" {
		return errors.New("latest verification failed")
	}
	return nil
}

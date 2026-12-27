package printer

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/kakengloh/tsk/entity"
)

func revisions(repos map[string]string) string {
	var pairs []string
	for _, owner := range slices.Sorted(maps.Keys(repos)) {
		sha := repos[owner]
		if sha == "" {
			sha = "pending"
		}
		pairs = append(pairs, owner+"="+sha)
	}
	return strings.Join(pairs, ", ")
}

func (p *Printer) PrintVerification(v entity.Verification, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(v)
	}
	if _, err := fmt.Fprintf(p.Stdout, "Verification: %s  coordinator=%s  tester=%s\nSubmissions: %s\n", v.State, v.Coordinator, v.Tester, revisions(v.Repos)); err != nil {
		return err
	}
	if v.Latest != nil {
		return p.PrintEvidence([]entity.Evidence{*v.Latest}, false)
	}
	return nil
}

func (p *Printer) PrintEvidence(history []entity.Evidence, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(history)
	}
	for _, e := range history {
		if _, err := fmt.Fprintf(p.Stdout, "%s %s %s  %s  suite=%s  report=%s\n", e.RecordedAt.Format(time.RFC3339), e.Tester, e.Result, revisions(e.Tested), e.Suite, e.Report); err != nil {
			return err
		}
	}
	return nil
}

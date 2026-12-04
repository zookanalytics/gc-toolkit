package rigboard

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

// ReadStuck reads the stuck prompts the board names on the rows of the work
// they hold up, at now: the prompt alert's open incidents in the pack's
// directory under the city's root, kept while Gas City still lists their
// session waiting at them ([session.Stuck]). Gas City's list is
// GET /v0/city/{city}/pending, which answers every prompt sessions wait at in
// one answer and leaves out a session it could not ask, so that session's
// prompt reads as answered until a read lists it again.
func ReadStuck(ctx context.Context, api Supervisor, cityRoot string, now time.Time) ([]session.Prompt, error) {
	if cityRoot == "" {
		return nil, errors.New("the city's root is not known, so the prompt alert's ledger cannot be found")
	}
	var waiting struct {
		Items []session.Listed `json:"items"`
	}
	found, err := api.JSON(ctx, &waiting, "/pending", nil)
	if err == nil && !found {
		err = errors.New("the supervisor answered 404")
	}
	if err != nil {
		return nil, fmt.Errorf("read the prompts sessions wait at: %w", err)
	}
	return session.Stuck(arm.PackDir(cityRoot), waiting.Items, now)
}

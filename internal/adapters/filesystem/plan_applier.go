package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/efeertugrul/fileToProject/internal/core/entities"
)

type PlanApplier struct {
	fs *LocalFS
}

func NewPlanApplier(fs *LocalFS) *PlanApplier {
	return &PlanApplier{fs: fs}
}

func (a *PlanApplier) ApplyPlan(plan entities.Plan) (entities.Result, error) {
	result := entities.Result{
		PlanID:      plan.ID,
		CompletedAt: time.Now().UTC(),
	}

	for _, action := range plan.Actions {
		if err := a.applyAction(action); err != nil {
			result.Errors = append(result.Errors, err.Error())
			continue
		}
		result.Applied++
	}

	return result, nil
}

func (a *PlanApplier) applyAction(action entities.Action) error {
	if a.fs == nil {
		return fmt.Errorf("filesystem is not configured")
	}

	target, err := a.fs.sanitizer.Resolve(action.Path)
	if err != nil {
		return err
	}

	switch action.Type {
	case entities.ActionCreateDir:
		return os.MkdirAll(target, 0o755)
	case entities.ActionCreateFile:
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			if os.IsExist(err) {
				return nil
			}
			return err
		}
		return f.Close()
	case entities.ActionWriteFile:
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, []byte(action.Content), 0o644)
	case entities.ActionDeletePath:
		return os.RemoveAll(target)
	default:
		return fmt.Errorf("unsupported action type %q", action.Type)
	}
}

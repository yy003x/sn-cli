package managedsession

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yy003x/sn-cli/internal/domain/identity"
)

func (service *Service) List(filter ListFilter) ([]Session, error) {
	if err := ValidateListFilter(filter); err != nil {
		return nil, err
	}
	return service.store.list(filter)
}

// ValidateListFilter defines the Session state filter shared by CLI, HTTP,
// Service, and Store callers.
func ValidateListFilter(filter ListFilter) error {
	switch filter.State {
	case "", SessionIdle, SessionActive, SessionBlocked, SessionArchived:
	default:
		return fmt.Errorf(
			"state must be idle, active, blocked, or archived",
		)
	}
	switch filter.Interface {
	case "", InterfaceManaged:
		return nil
	default:
		return fmt.Errorf("interface must be managed")
	}
}

func (service *Service) Create(retention Retention) (Session, error) {
	sessionID, err := NewID()
	if err != nil {
		return Session{}, err
	}
	return service.CreateWithID(sessionID, retention)
}

// CreateWithID creates an empty managed Session using a caller-generated
// canonical identity.
func (service *Service) CreateWithID(
	sessionID string,
	retention Retention,
) (Session, error) {
	return service.createWithID(sessionID, retention, InterfaceManaged)
}

func (service *Service) createWithID(
	sessionID string,
	retention Retention,
	interfaceKind Interface,
) (Session, error) {
	if err := identity.Validate(sessionID, "session"); err != nil {
		return Session{}, err
	}
	switch retention {
	case "", RetentionEphemeral, RetentionStandard, RetentionPinned:
	default:
		return Session{}, fmt.Errorf("unsupported retention %q", retention)
	}
	switch interfaceKind {
	case InterfaceManaged:
	default:
		return Session{}, fmt.Errorf(
			"unsupported Session interface %q", interfaceKind,
		)
	}
	var value Session
	err := service.store.withLock(sessionID, func() error {
		if _, loadErr := service.store.loadSession(sessionID); loadErr == nil {
			return fmt.Errorf("%w: Session %s already exists", ErrConflict, sessionID)
		} else if !errors.Is(loadErr, os.ErrNotExist) {
			return loadErr
		}
		var createErr error
		value, createErr = service.loadOrCreateSessionWithInterface(
			sessionID, retention, interfaceKind, service.now().UTC(),
		)
		return createErr
	})
	return value, err
}

func (service *Service) Get(sessionID string) (Session, error) {
	if err := identity.Validate(sessionID, "session"); err != nil {
		return Session{}, err
	}
	var value Session
	err := service.store.withLock(sessionID, func() error {
		var err error
		value, err = service.store.loadSession(sessionID)
		return err
	})
	return value, err
}

func (service *Service) Messages(
	sessionID string,
	afterSequence uint64,
) ([]MessageRecord, error) {
	if err := identity.Validate(sessionID, "session"); err != nil {
		return nil, err
	}
	var values []MessageRecord
	err := service.store.withLock(sessionID, func() error {
		if _, err := service.store.loadSession(sessionID); err != nil {
			return err
		}
		var err error
		values, err = service.store.messages(sessionID)
		return err
	})
	if err != nil || afterSequence == 0 {
		return values, err
	}
	filtered := values[:0]
	for _, value := range values {
		if value.Sequence > afterSequence {
			filtered = append(filtered, value)
		}
	}
	return filtered, nil
}

func (service *Service) Events(
	sessionID string,
	afterSequence uint64,
) ([]EventRecord, error) {
	if err := identity.Validate(sessionID, "session"); err != nil {
		return nil, err
	}
	var values []EventRecord
	err := service.store.withLock(sessionID, func() error {
		if _, err := service.store.loadSession(sessionID); err != nil {
			return err
		}
		var err error
		values, err = service.store.events(sessionID)
		return err
	})
	if err != nil || afterSequence == 0 {
		return values, err
	}
	filtered := values[:0]
	for _, value := range values {
		if value.Sequence > afterSequence {
			filtered = append(filtered, value)
		}
	}
	return filtered, nil
}

func (service *Service) Executions(
	sessionID string,
) ([]Execution, error) {
	if err := identity.Validate(sessionID, "session"); err != nil {
		return nil, err
	}
	var values []Execution
	err := service.store.withLock(sessionID, func() error {
		if _, err := service.store.loadSession(sessionID); err != nil {
			return err
		}
		root, err := service.store.openSessionRoot(sessionID)
		if err != nil {
			return err
		}
		defer root.close()
		directory, err := root.openDirectory("executions", false)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer directory.close()
		entries, err := directory.entries()
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if !entry.isRegular() ||
				filepath.Ext(entry.name) != ".json" {
				continue
			}
			current, err := service.store.loadExecution(
				sessionID, strings.TrimSuffix(entry.name, ".json"),
			)
			if err != nil {
				return err
			}
			values = append(values, current)
		}
		return nil
	})
	sort.Slice(values, func(left, right int) bool {
		if values[left].UpdatedAt.Equal(values[right].UpdatedAt) {
			return values[left].ID < values[right].ID
		}
		return values[left].UpdatedAt.After(values[right].UpdatedAt)
	})
	return values, err
}

func (service *Service) Execution(
	sessionID, executionID string,
) (Execution, error) {
	if err := identity.Validate(sessionID, "session"); err != nil {
		return Execution{}, err
	}
	if err := identity.Validate(executionID, "execution"); err != nil {
		return Execution{}, err
	}
	var value Execution
	err := service.store.withLock(sessionID, func() error {
		var err error
		value, err = service.store.loadExecution(sessionID, executionID)
		return err
	})
	return value, err
}

func (service *Service) ConfigureRetention(
	sessionID string,
	retention Retention,
) (Session, error) {
	switch retention {
	case RetentionEphemeral, RetentionStandard, RetentionPinned:
	default:
		return Session{}, fmt.Errorf("unsupported retention %q", retention)
	}
	var value Session
	err := service.store.withLock(sessionID, func() error {
		var err error
		value, err = service.store.loadSession(sessionID)
		if err != nil {
			return err
		}
		value.Retention = retention
		value.UpdatedAt = service.now().UTC()
		return service.store.writeSession(value)
	})
	return value, err
}

func (service *Service) Delete(sessionID string) (string, error) {
	if err := identity.Validate(sessionID, "session"); err != nil {
		return "", err
	}
	if pending, err := service.store.readTrashMoveJournal(sessionID); err == nil {
		target := filepath.Join(
			service.store.sessionsDir, pending.TargetRelative,
		)
		err = service.store.withSessionFileLock(sessionID, func() error {
			return service.store.finishTrashMove(pending)
		})
		return target, err
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	var target string
	err := service.store.withLock(sessionID, func() error {
		value, err := service.store.loadSession(sessionID)
		if err != nil {
			return err
		}
		if value.State == SessionActive || value.State == SessionBlocked {
			return fmt.Errorf(
				"%w: cannot delete %s session", ErrConflict, value.State,
			)
		}
		stamp := service.now().UTC().Format("20060102T150405.000000000Z")
		target = filepath.Join(service.store.historyDir, "trash", stamp, sessionID)
		target, err = service.store.durableMoveSession(sessionID, target)
		return err
	})
	return target, err
}

func (service *Service) GC(options GCOptions) (GCResult, error) {
	if _, err := service.store.recoverTrashMoves(); err != nil {
		return GCResult{}, err
	}
	if options.OlderThan <= 0 {
		options.OlderThan = 24 * time.Hour
	}
	if options.Limit <= 0 || options.Limit > 1000 {
		options.Limit = 100
	}
	values, err := service.List(ListFilter{})
	if err != nil {
		return GCResult{}, err
	}
	cutoff := service.now().UTC().Add(-options.OlderThan)
	var candidates []string
	for _, value := range values {
		if len(candidates) >= options.Limit {
			break
		}
		if value.Retention == RetentionEphemeral &&
			value.State == SessionIdle &&
			value.UpdatedAt.Before(cutoff) {
			candidates = append(candidates, value.ID)
		}
	}
	sort.Strings(candidates)
	result := GCResult{
		DryRun: !options.Apply, Candidates: candidates, Skipped: []string{},
	}
	if !options.Apply {
		return result, nil
	}
	result.Moved, result.Skipped, err = service.applyGCCandidates(
		candidates, cutoff,
	)
	if err != nil {
		return result, err
	}
	return result, nil
}

func (service *Service) applyGCCandidates(
	candidates []string,
	cutoff time.Time,
) ([]string, []string, error) {
	var moved []string
	skipped := make([]string, 0)
	for _, sessionID := range candidates {
		candidateMoved := false
		candidateSkipped := false
		err := service.store.withLock(sessionID, func() error {
			value, err := service.store.loadSession(sessionID)
			if errors.Is(err, os.ErrNotExist) {
				candidateSkipped = true
				return nil
			}
			if err != nil {
				return err
			}
			if value.Retention != RetentionEphemeral ||
				value.State != SessionIdle ||
				!value.UpdatedAt.Before(cutoff) {
				candidateSkipped = true
				return nil
			}
			stamp := service.now().UTC().Format("20060102T150405.000000000Z")
			target := filepath.Join(
				service.store.historyDir, "trash", stamp, sessionID,
			)
			if _, err := service.store.durableMoveSession(
				sessionID, target,
			); err != nil {
				return err
			}
			candidateMoved = true
			return nil
		})
		if err != nil {
			return moved, skipped, err
		}
		switch {
		case candidateMoved:
			moved = append(moved, sessionID)
		case candidateSkipped:
			skipped = append(skipped, sessionID)
		}
	}
	return moved, skipped, nil
}

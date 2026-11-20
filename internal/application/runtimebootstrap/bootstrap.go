package runtimebootstrap

import (
	"fmt"
	"github.com/yy003x/sn-cli/internal/application/modelruntime"
	"github.com/yy003x/sn-cli/internal/infrastructure/layout"
	"github.com/yy003x/sn-cli/pkg/model"
	"github.com/yy003x/sn-cli/pkg/profile"
	"github.com/yy003x/sn-cli/pkg/session"
)

type ProfileServices struct {
	Profiles *profile.Catalog
	Models   model.Generator
}

func LoadProfileServices(paths layout.Paths, reservedProfileIDs ...string) (*ProfileServices, error) {
	core, err := modelruntime.Load(paths, reservedProfileIDs...)
	if err != nil {
		return nil, err
	}
	return &ProfileServices{
		Profiles: core.Profiles,
		Models:   model.NewResilientModel(core.Models, model.DefaultRetryPolicy()),
	}, nil
}

type SessionServices struct {
	*ProfileServices
	Sessions *session.Service
}

type SessionMaintenanceServices struct {
	Sessions *session.Service
}

func LoadSessionServices(
	paths layout.Paths,
	reservedProfileIDs ...string,
) (*SessionServices, error) {
	core, err := LoadProfileServices(paths, reservedProfileIDs...)
	if err != nil {
		return nil, err
	}
	sessions, err := loadSessionExecutionService(paths, core)
	if err != nil {
		return nil, err
	}
	return &SessionServices{ProfileServices: core, Sessions: sessions}, nil
}

func LoadSessionMaintenanceServices(
	paths layout.Paths,
) (*SessionMaintenanceServices, error) {
	sessionStore, err := session.NewStore(
		paths.SessionsDir, paths.StateDir,
	)
	if err != nil {
		return nil, fmt.Errorf("build Session store: %w", err)
	}
	sessions, err := session.NewMaintenanceService(sessionStore)
	if err != nil {
		return nil, fmt.Errorf("build Session maintenance service: %w", err)
	}
	return &SessionMaintenanceServices{Sessions: sessions}, nil
}

func loadSessionExecutionService(
	paths layout.Paths,
	core *ProfileServices,
) (*session.Service, error) {
	sessionStore, err := session.NewStore(
		paths.SessionsDir, paths.StateDir,
	)
	if err != nil {
		return nil, fmt.Errorf("build Session store: %w", err)
	}
	sessions, err := session.NewService(session.ServiceOptions{
		Store: sessionStore, Profiles: core.Profiles, Models: core.Models,
		LogsDir: paths.LogsDir,
	})
	if err != nil {
		return nil, fmt.Errorf("build Session service: %w", err)
	}
	return sessions, nil
}

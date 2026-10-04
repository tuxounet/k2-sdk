package app

import "fmt"

func (s *Service) Init() error {
	app := s.GetKernel().GetApp()
	s.GetLogger().InfoF("[INIT] loading app %s", app.GetName())
	k := s.GetKernel()
	app.SetKernel(k)

	appLogger := s.GetLogger().CreateSubLogger(app.GetName())
	app.SetLogger(appLogger)

	// Apply app-level configuration and environment overrides BEFORE
	// constructing controllers. Controller constructors run lazily inside
	// component.GetControllers() below and commonly read the config service
	// at construction time, so they must already observe these values.
	// Both sources are applied again after the component/controller
	// configuration merge to preserve the existing precedence:
	// kernel defaults < component configs < controller configs < app config < env vars.
	err := s.applyAppConfig()
	if err != nil {
		return err
	}
	err = s.applyEnvVars()
	if err != nil {
		return err
	}

	components := app.GetComponents()
	for _, component := range components {

		compConf := component.GetConfig()
		if compConf != nil {
			err := s.getConfigService().LoadFromEmbedFS(fmt.Sprintf("%s/%s", app.GetName(), component.GetName()), "config", compConf)
			if err != nil {
				return fmt.Errorf("failed to load config for component %s: %w", component.GetName(), err)
			}
			s.GetLogger().TraceF("[INIT] inited config for component %s", component.GetName())
		}

		controllers := component.GetControllers()

		for _, ctrl := range controllers {
			conf := ctrl.GetConfig()
			if conf != nil {
				err := s.getConfigService().LoadFromEmbedFS(fmt.Sprintf("%s/%s/%s", app.GetName(), component.GetName(), ctrl.GetName()), "config", conf)
				if err != nil {
					return fmt.Errorf("failed to load config for controller %s in component %s: %w", ctrl.GetName(), component.GetName(), err)
				}
			}
			err := ctrl.Init()
			if err != nil {
				return fmt.Errorf("controller %s in component %s init failed: %w", ctrl.GetName(), component.GetName(), err)
			}
			s.GetLogger().TraceF("[INIT] inited controller %s", ctrl.GetName())
		}

	}

	// Re-apply app-level configuration and environment overrides so they keep
	// overriding embedded component/controller defaults (unchanged
	// precedence). This second pass is idempotent: it re-merges the same
	// sources, leaving the final config identical to a single late
	// application while still making the values visible to constructors.
	err = s.applyAppConfig()
	if err != nil {
		return err
	}
	err = s.applyEnvVars()
	if err != nil {
		return err
	}

	s.GetLogger().InfoF("[INIT] app %s loaded (%d components)", app.GetName(), len(components))
	return nil
}

// applyAppConfig merges the app-level embedded configuration into the config
// service. It is applied before controller construction (so constructors
// observe app-level values) and re-applied after the component/controller
// configuration merge (so the app configuration keeps overriding embedded
// component/controller defaults).
func (s *Service) applyAppConfig() error {
	app := s.GetKernel().GetApp()
	config := app.GetConfig()
	if config == nil {
		return nil
	}

	s.GetLogger().TraceF("[INIT] init config for app %s", app.GetName())
	err := s.getConfigService().LoadFromEmbedFS("app", "config", config)
	if err != nil {
		return fmt.Errorf("failed to load config for app %s: %w", app.GetName(), err)
	}
	s.GetLogger().TraceF("[INIT] inited config for app %s", app.GetName())
	return nil
}

// applyEnvVars overrides the configuration with K2_-prefixed environment
// variables. Like the app configuration, it is applied before controller
// construction (so constructors observe environment values) and re-applied
// after the configuration merge (so environment variables keep the highest
// precedence).
func (s *Service) applyEnvVars() error {
	app := s.GetKernel().GetApp()
	s.GetLogger().TraceF("[INIT] load env vars for app %s", app.GetName())
	err := s.getConfigService().LoadFromEnvVars("host")
	if err != nil {
		return fmt.Errorf("failed to load env vars for host: %w", err)
	}
	s.GetLogger().TraceF("[INIT] loaded env vars for app %s", app.GetName())
	return nil
}

func (s *Service) Start() error {

	s.GetLogger().InfoF("[START] starting app controllers")
	components := s.GetKernel().GetApp().GetComponents()
	for _, component := range components {

		controllers := component.GetControllers()

		for _, ctrl := range controllers {
			err := ctrl.Start()
			if err != nil {
				return fmt.Errorf("controller %s in component %s start failed: %w", ctrl.GetName(), component.GetName(), err)
			}
			s.GetLogger().TraceF("[START] started controller %s", ctrl.GetName())
		}

	}

	return nil
}

func (s *Service) Stop() error {

	components := s.GetKernel().GetApp().GetComponents()
	for _, component := range components {

		controllers := component.GetControllers()

		for _, ctrl := range controllers {
			err := ctrl.Stop()
			if err != nil {
				s.GetLogger().ErrorF("controller %s in component %s stop failed: %s", ctrl.GetName(), component.GetName(), err.Error())
				return fmt.Errorf("controller %s in component %s stop failed: %w", ctrl.GetName(), component.GetName(), err)
			}
			s.GetLogger().TraceF("[STOP] stopped controller %s", ctrl.GetName())
		}

	}

	return nil
}

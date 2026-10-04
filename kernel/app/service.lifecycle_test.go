package app

import (
	"embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tuxounet/k2-sdk/bases"
	"github.com/tuxounet/k2-sdk/kernel/config"
	"github.com/tuxounet/k2-sdk/testutils"
	"github.com/tuxounet/k2-sdk/testutils/appconfig"
	"github.com/tuxounet/k2-sdk/testutils/ctrlconfig"
	"github.com/tuxounet/k2-sdk/types"
)

// fixtureApp wraps MockApp to serve an embedded app-level configuration.
type fixtureApp struct {
	*testutils.MockApp
	config *embed.FS
}

func (a *fixtureApp) GetConfig() *embed.FS {
	return a.config
}

// configObserver records the config values a controller constructor sees.
type configObserver struct {
	constructed int
	issuer      string
	clientID    string
	region      string
	overrideKey string
}

// newTestLifecycle builds a mock kernel with a real config service and a
// fixture app, mirroring the service wiring of the real kernel boot.
func newTestLifecycle(t *testing.T, app types.IApp) *config.Service {
	t.Helper()
	kernel := testutils.NewMockKernel("test-kernel", "1.0")
	configService := config.NewService(kernel)
	kernel.SetService(configService)
	require.NoError(t, configService.Init())
	app.SetKernel(kernel)
	kernel.SetApp(app)
	return configService.(*config.Service)
}

func TestInit_ControllersObserveAppConfigAndEnvVars(t *testing.T) {
	app := &fixtureApp{
		MockApp: testutils.NewMockApp("test-app", "1.0"),
		config:  &appconfig.AppConfig,
	}
	configService := newTestLifecycle(t, app)

	observer := &configObserver{}
	ctor := func(comp types.IAppComponent) types.IAppController {
		observer.constructed++
		svc := comp.GetApp().GetKernel().GetService(config.ServiceKey).(*config.Service)
		observer.issuer, _ = svc.GetAsStringOrDefault("cognito.issuer", "")
		observer.clientID, _ = svc.GetAsStringOrDefault("cognito.client_id", "")
		observer.region, _ = svc.GetAsStringOrDefault("cognito.region", "")
		base := bases.NewBaseAppController(comp, "test-ctrl", 10, nil, types.AccessPolicyPublic)
		return &base
	}
	component := bases.NewBaseAppComponent(
		app, "test-comp", 10,
		nil, nil, nil,
		types.AccessPolicyPublic,
		[]types.AppControllerCtor{ctor},
	)
	app.SetComponents([]types.IAppComponent{component})

	t.Setenv("K2_COGNITO_ISSUER", "https://issuer.from-env")
	t.Setenv("K2_COGNITO_CLIENT_ID", "client-from-env")

	service := NewService(app.GetKernel())
	require.NoError(t, service.Init())

	// The controller constructor ran exactly once, after app config and env
	// vars were applied: it observes the env-provided values and the
	// app-config-only key.
	require.Equal(t, 1, observer.constructed)
	assert.Equal(t, "https://issuer.from-env", observer.issuer)
	assert.Equal(t, "client-from-env", observer.clientID)
	assert.Equal(t, "eu-west-3", observer.region)

	// Final config keeps the documented precedence: env vars override app
	// config, which is merged over kernel defaults.
	issuer, err := configService.GetAsString("cognito.issuer")
	require.NoError(t, err)
	assert.Equal(t, "https://issuer.from-env", issuer)

	clientID, err := configService.GetAsString("cognito.client_id")
	require.NoError(t, err)
	assert.Equal(t, "client-from-env", clientID)

	region, err := configService.GetAsString("cognito.region")
	require.NoError(t, err)
	assert.Equal(t, "eu-west-3", region)
}

func TestInit_ControllersObserveAppConfigWithoutEnvVars(t *testing.T) {
	app := &fixtureApp{
		MockApp: testutils.NewMockApp("test-app", "1.0"),
		config:  &appconfig.AppConfig,
	}
	newTestLifecycle(t, app)

	observer := &configObserver{}
	ctor := func(comp types.IAppComponent) types.IAppController {
		observer.constructed++
		svc := comp.GetApp().GetKernel().GetService(config.ServiceKey).(*config.Service)
		observer.issuer, _ = svc.GetAsStringOrDefault("cognito.issuer", "")
		observer.clientID, _ = svc.GetAsStringOrDefault("cognito.client_id", "")
		base := bases.NewBaseAppController(comp, "test-ctrl", 10, nil, types.AccessPolicyPublic)
		return &base
	}
	component := bases.NewBaseAppComponent(
		app, "test-comp", 10,
		nil, nil, nil,
		types.AccessPolicyPublic,
		[]types.AppControllerCtor{ctor},
	)
	app.SetComponents([]types.IAppComponent{component})

	service := NewService(app.GetKernel())
	require.NoError(t, service.Init())

	require.Equal(t, 1, observer.constructed)
	assert.Equal(t, "https://issuer.from-app-config", observer.issuer)
	assert.Equal(t, "client-from-app-config", observer.clientID)
}

func TestInit_EnvVarsStillOverrideControllerConfig(t *testing.T) {
	// A controller whose embedded config defines `fixture.override_key`, and
	// an env var that overrides the same key. The constructor must observe
	// the env value, and the final config must still be the env value: the
	// env override is re-applied after the controller config merge.
	app := testutils.NewMockApp("test-app", "1.0")
	newTestLifecycle(t, app)

	observer := &configObserver{}
	ctor := func(comp types.IAppComponent) types.IAppController {
		observer.constructed++
		svc := comp.GetApp().GetKernel().GetService(config.ServiceKey).(*config.Service)
		observer.overrideKey, _ = svc.GetAsStringOrDefault("fixture.override_key", "")
		base := bases.NewBaseAppController(comp, "test-ctrl", 10, &ctrlconfig.CtrlConfig, types.AccessPolicyPublic)
		return &base
	}
	component := bases.NewBaseAppComponent(
		app, "test-comp", 10,
		nil, nil, nil,
		types.AccessPolicyPublic,
		[]types.AppControllerCtor{ctor},
	)
	app.SetComponents([]types.IAppComponent{component})

	t.Setenv("K2_FIXTURE_OVERRIDE_KEY", "from-env")

	service := NewService(app.GetKernel())
	require.NoError(t, service.Init())

	require.Equal(t, 1, observer.constructed)
	assert.Equal(t, "from-env", observer.overrideKey)

	value, err := app.GetKernel().GetService(config.ServiceKey).(*config.Service).GetAsString("fixture.override_key")
	require.NoError(t, err)
	assert.Equal(t, "from-env", value)
}

func TestInit_NoConfigNoComponents(t *testing.T) {
	app := testutils.NewMockApp("test-app", "1.0")
	newTestLifecycle(t, app)

	service := NewService(app.GetKernel())
	require.NoError(t, service.Init())
}

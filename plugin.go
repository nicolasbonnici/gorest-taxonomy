package taxonomy

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest-taxonomy/migrations"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/logger"
	"github.com/nicolasbonnici/gorest/plugin"
)

const modulePath = "github.com/nicolasbonnici/gorest-taxonomy"

var (
	_ plugin.Plugin            = (*TaxonomyPlugin)(nil)
	_ plugin.EndpointSetup     = (*TaxonomyPlugin)(nil)
	_ plugin.ManifestProvider  = (*TaxonomyPlugin)(nil)
	_ plugin.MigrationProvider = (*TaxonomyPlugin)(nil)
	_ plugin.OpenAPIProvider   = (*TaxonomyPlugin)(nil)
)

type TaxonomyPlugin struct {
	config  Config
	db      database.Database
	service *TaxonomyService
}

type ServiceProvider interface {
	GetService() *TaxonomyService
}

func (p *TaxonomyPlugin) GetService() *TaxonomyService {
	return p.service
}

func NewPlugin() plugin.Plugin {
	return &TaxonomyPlugin{}
}

func (p *TaxonomyPlugin) Name() string {
	return "taxonomy"
}

func (p *TaxonomyPlugin) Manifest() plugin.Manifest {
	write := []plugin.Route{}
	for _, base := range []string{"/categories", "/tags"} {
		write = append(write,
			plugin.Route{Method: fiber.MethodPost, Path: base},
			plugin.Route{Method: fiber.MethodPut, Path: base + "/:id"},
			plugin.Route{Method: fiber.MethodDelete, Path: base + "/:id"},
			plugin.Route{Method: fiber.MethodPost, Path: base + "/:id/resources"},
			plugin.Route{Method: fiber.MethodDelete, Path: base + "/:id/resources/:resource/:resource_id"},
		)
	}
	return plugin.Manifest{
		Version:     plugin.ModuleVersion(modulePath),
		GoREST:      ">=0.8.0 <0.9.0",
		WriteRoutes: write,
	}
}

func (p *TaxonomyPlugin) Initialize(raw map[string]any) error {
	cfg, env, err := plugin.DecodeConfig[Config](raw)
	if err != nil {
		return err
	}
	cfg.Database = env.DB
	cfg.AuthMiddleware = env.AuthMiddleware()
	p.config, p.db = *cfg, env.DB

	if p.db != nil {
		p.service = NewTaxonomyService(p.db, &p.config)
	}
	return nil
}

func (p *TaxonomyPlugin) SetupEndpoints(router fiber.Router) error {
	if p.db == nil {
		logger.Log.Warn("Taxonomy plugin database not initialized, skipping endpoint registration")
		return nil
	}

	RegisterRoutesWithService(router, p.db, &p.config, p.service)

	logger.Log.Info("Taxonomy plugin endpoints registered")
	return nil
}

func (p *TaxonomyPlugin) MigrationSource() any {
	return migrations.GetMigrations()
}

func (p *TaxonomyPlugin) MigrationDependencies() []string {
	return []string{}
}

func (p *TaxonomyPlugin) GetOpenAPIResources() []plugin.OpenAPIResource {
	return []plugin.OpenAPIResource{
		{
			Name:          "category",
			PluralName:    "categories",
			BasePath:      "/categories",
			Tags:          []string{"Taxonomy"},
			ResponseModel: CategoryResponseDTO{},
			CreateModel:   CategoryCreateDTO{},
			UpdateModel:   CategoryUpdateDTO{},
			Description:   "Hierarchical categories for any resource type",
		},
		{
			Name:          "tag",
			PluralName:    "tags",
			BasePath:      "/tags",
			Tags:          []string{"Taxonomy"},
			ResponseModel: TagResponseDTO{},
			CreateModel:   TagCreateDTO{},
			UpdateModel:   TagUpdateDTO{},
			Description:   "Flat tags for any resource type",
		},
	}
}

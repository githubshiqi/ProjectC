package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"projectName/pkg/filestore"
	"projectName/pkg/log"
)

// ──────────────────────────────────────────────
// TableOps — generic CRUD operations for a table
// ──────────────────────────────────────────────

type TableOps struct {
	List   func() ([]map[string]interface{}, error)
	Get    func(id string) (map[string]interface{}, bool, error)
	Create func(data map[string]interface{}) error
	Update func(id string, data map[string]interface{}) error
	Delete func(id string) error
}

// ──────────────────────────────────────────────
// DatabaseHandler
// ──────────────────────────────────────────────

type DatabaseHandler struct {
	store    *filestore.Store
	logger   *log.Logger
	registry map[string]TableOps
}

func NewDatabaseHandler(store *filestore.Store, logger *log.Logger) *DatabaseHandler {
	h := &DatabaseHandler{
		store:    store,
		logger:   logger,
		registry: make(map[string]TableOps),
	}
	h.registerTables()
	return h
}

func (h *DatabaseHandler) registerTables() {
	// ── Brand ──────────────────────────────────
	h.registry["brand"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetBrands()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetBrands()
			if err != nil {
				return nil, false, err
			}
			for _, r := range records {
				if r.ID == id {
					m := toMap(r)
					return m, true, nil
				}
			}
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetBrands()
			if err != nil {
				return err
			}
			b := filestore.Brand{}
			fromMap(data, &b)
			b.ID = genID("brand", len(records))
			b.CreatedAt = now()
			b.UpdatedAt = now()
			records = append(records, b)
			return h.store.SaveBrands(records)
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetBrands()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					fromMap(data, &records[i])
					records[i].ID = id
					records[i].UpdatedAt = now()
					return h.store.SaveBrands(records)
				}
			}
			return fmt.Errorf("brand not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetBrands()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					records = append(records[:i], records[i+1:]...)
					return h.store.SaveBrands(records)
				}
			}
			return fmt.Errorf("brand not found: %s", id)
		},
	}


	// ── BrandTone ──────────────────────────────
	h.registry["brand-tone"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetBrandTones()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetBrandTones()
			if err != nil { return nil, false, err }
			for _, r := range records { if r.ID == id { return toMap(r), true, nil } }
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetBrandTones()
			if err != nil { return err }
			t := filestore.BrandTone{}; fromMap(data, &t)
			t.ID = genID("tone", len(records)); t.CreatedAt = now(); t.UpdatedAt = now()
			return h.store.SaveBrandTones(append(records, t))
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetBrandTones()
			if err != nil { return err }
			for i, r := range records { if r.ID == id { fromMap(data, &records[i]); records[i].ID = id; records[i].UpdatedAt = now(); return h.store.SaveBrandTones(records) } }
			return fmt.Errorf("brand tone not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetBrandTones()
			if err != nil { return err }
			for i, r := range records { if r.ID == id { return h.store.SaveBrandTones(append(records[:i], records[i+1:]...)) } }
			return fmt.Errorf("brand tone not found: %s", id)
		},
	}

	// ── BrandValues ────────────────────────────
	h.registry["brand-values"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetBrandValues()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetBrandValues()
			if err != nil { return nil, false, err }
			for _, r := range records { if r.ID == id { return toMap(r), true, nil } }
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetBrandValues()
			if err != nil { return err }
			v := filestore.BrandValue{}; fromMap(data, &v)
			v.ID = genID("value", len(records)); v.CreatedAt = now(); v.UpdatedAt = now()
			return h.store.SaveBrandValues(append(records, v))
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetBrandValues()
			if err != nil { return err }
			for i, r := range records { if r.ID == id { fromMap(data, &records[i]); records[i].ID = id; records[i].UpdatedAt = now(); return h.store.SaveBrandValues(records) } }
			return fmt.Errorf("brand value not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetBrandValues()
			if err != nil { return err }
			for i, r := range records { if r.ID == id { return h.store.SaveBrandValues(append(records[:i], records[i+1:]...)) } }
			return fmt.Errorf("brand value not found: %s", id)
		},
	}

	// ── BrandKeywords ───────────────────────────
	h.registry["brand-keywords"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetBrandKeywords()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetBrandKeywords()
			if err != nil { return nil, false, err }
			for _, r := range records { if r.ID == id { return toMap(r), true, nil } }
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetBrandKeywords()
			if err != nil { return err }
			k := filestore.BrandKeyword{}; fromMap(data, &k)
			k.ID = genID("keyword", len(records)); k.CreatedAt = now(); k.UpdatedAt = now()
			return h.store.SaveBrandKeywords(append(records, k))
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetBrandKeywords()
			if err != nil { return err }
			for i, r := range records { if r.ID == id { fromMap(data, &records[i]); records[i].ID = id; records[i].UpdatedAt = now(); return h.store.SaveBrandKeywords(records) } }
			return fmt.Errorf("keyword not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetBrandKeywords()
			if err != nil { return err }
			for i, r := range records { if r.ID == id { return h.store.SaveBrandKeywords(append(records[:i], records[i+1:]...)) } }
			return fmt.Errorf("keyword not found: %s", id)
		},
	}

	// ── BrandForbidden ──────────────────────────
	h.registry["brand-forbidden"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetBrandForbiddens()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetBrandForbiddens()
			if err != nil { return nil, false, err }
			for _, r := range records { if r.ID == id { return toMap(r), true, nil } }
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetBrandForbiddens()
			if err != nil { return err }
			f := filestore.BrandForbidden{}; fromMap(data, &f)
			f.ID = genID("forbidden", len(records)); f.CreatedAt = now(); f.UpdatedAt = now()
			return h.store.SaveBrandForbiddens(append(records, f))
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetBrandForbiddens()
			if err != nil { return err }
			for i, r := range records { if r.ID == id { fromMap(data, &records[i]); records[i].ID = id; records[i].UpdatedAt = now(); return h.store.SaveBrandForbiddens(records) } }
			return fmt.Errorf("forbidden phrase not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetBrandForbiddens()
			if err != nil { return err }
			for i, r := range records { if r.ID == id { return h.store.SaveBrandForbiddens(append(records[:i], records[i+1:]...)) } }
			return fmt.Errorf("forbidden phrase not found: %s", id)
		},
	}

	// ── Products ───────────────────────────────
	h.registry["products"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetProducts()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetProducts()
			if err != nil {
				return nil, false, err
			}
			for _, r := range records {
				if r.ID == id {
					return toMap(r), true, nil
				}
			}
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetProducts()
			if err != nil {
				return err
			}
			p := filestore.Product{}
			fromMap(data, &p)
			p.ID = genID("prod", len(records))
			p.CreatedAt = now()
			p.UpdatedAt = now()
			records = append(records, p)
			return h.store.SaveProducts(records)
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetProducts()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					fromMap(data, &records[i])
					records[i].ID = id
					records[i].UpdatedAt = now()
					return h.store.SaveProducts(records)
				}
			}
			return fmt.Errorf("product not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetProducts()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					records = append(records[:i], records[i+1:]...)
					return h.store.SaveProducts(records)
				}
			}
			return fmt.Errorf("product not found: %s", id)
		},
	}

	// ── Persona ────────────────────────────────
	h.registry["persona"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetPersonas()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetPersonas()
			if err != nil {
				return nil, false, err
			}
			for _, r := range records {
				if r.ID == id {
					return toMap(r), true, nil
				}
			}
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetPersonas()
			if err != nil {
				return err
			}
			p := filestore.Persona{}
			fromMap(data, &p)
			p.ID = genID("persona", len(records))
			p.CreatedAt = now()
			p.UpdatedAt = now()
			records = append(records, p)
			return h.store.SavePersonas(records)
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetPersonas()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					fromMap(data, &records[i])
					records[i].ID = id
					records[i].UpdatedAt = now()
					return h.store.SavePersonas(records)
				}
			}
			return fmt.Errorf("persona not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetPersonas()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					records = append(records[:i], records[i+1:]...)
					return h.store.SavePersonas(records)
				}
			}
			return fmt.Errorf("persona not found: %s", id)
		},
	}

	// ── Pain ───────────────────────────────────
	h.registry["pain"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetPains()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetPains()
			if err != nil {
				return nil, false, err
			}
			for _, r := range records {
				if r.ID == id {
					return toMap(r), true, nil
				}
			}
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetPains()
			if err != nil {
				return err
			}
			p := filestore.Pain{}
			fromMap(data, &p)
			p.ID = genID("pain", len(records))
			p.CreatedAt = now()
			p.UpdatedAt = now()
			records = append(records, p)
			return h.store.SavePains(records)
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetPains()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					fromMap(data, &records[i])
					records[i].ID = id
					records[i].UpdatedAt = now()
					return h.store.SavePains(records)
				}
			}
			return fmt.Errorf("pain not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetPains()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					records = append(records[:i], records[i+1:]...)
					return h.store.SavePains(records)
				}
			}
			return fmt.Errorf("pain not found: %s", id)
		},
	}

	// ── Evidence ───────────────────────────────
	h.registry["evidence"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetEvidences()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetEvidences()
			if err != nil {
				return nil, false, err
			}
			for _, r := range records {
				if r.ID == id {
					return toMap(r), true, nil
				}
			}
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetEvidences()
			if err != nil {
				return err
			}
			e := filestore.Evidence{}
			fromMap(data, &e)
			e.ID = genID("evi", len(records))
			e.CreatedAt = now()
			e.UpdatedAt = now()
			records = append(records, e)
			return h.store.SaveEvidences(records)
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetEvidences()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					fromMap(data, &records[i])
					records[i].ID = id
					records[i].UpdatedAt = now()
					return h.store.SaveEvidences(records)
				}
			}
			return fmt.Errorf("evidence not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetEvidences()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					records = append(records[:i], records[i+1:]...)
					return h.store.SaveEvidences(records)
				}
			}
			return fmt.Errorf("evidence not found: %s", id)
		},
	}

	// ── Content ────────────────────────────────
	h.registry["content"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetContents()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetContents()
			if err != nil {
				return nil, false, err
			}
			for _, r := range records {
				if r.ID == id {
					return toMap(r), true, nil
				}
			}
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetContents()
			if err != nil {
				return err
			}
			c := filestore.Content{}
			fromMap(data, &c)
			c.ID = genID("content", len(records))
			c.CreatedAt = now()
			c.UpdatedAt = now()
			records = append(records, c)
			return h.store.SaveContents(records)
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetContents()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					fromMap(data, &records[i])
					records[i].ID = id
					records[i].UpdatedAt = now()
					return h.store.SaveContents(records)
				}
			}
			return fmt.Errorf("content not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetContents()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					records = append(records[:i], records[i+1:]...)
					return h.store.SaveContents(records)
				}
			}
			return fmt.Errorf("content not found: %s", id)
		},
	}

	// ── Assets ─────────────────────────────────
	h.registry["assets"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetAssets()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetAssets()
			if err != nil {
				return nil, false, err
			}
			for _, r := range records {
				if r.ID == id {
					return toMap(r), true, nil
				}
			}
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetAssets()
			if err != nil {
				return err
			}
			a := filestore.Asset{}
			fromMap(data, &a)
			a.ID = genID("asset", len(records))
			a.CreatedAt = now()
			a.UpdatedAt = now()
			records = append(records, a)
			return h.store.SaveAssets(records)
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetAssets()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					fromMap(data, &records[i])
					records[i].ID = id
					records[i].UpdatedAt = now()
					return h.store.SaveAssets(records)
				}
			}
			return fmt.Errorf("asset not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetAssets()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					records = append(records[:i], records[i+1:]...)
					return h.store.SaveAssets(records)
				}
			}
			return fmt.Errorf("asset not found: %s", id)
		},
	}

	// ── Tasks ──────────────────────────────────
	h.registry["tasks"] = TableOps{
		List: func() ([]map[string]interface{}, error) {
			records, err := h.store.GetTasks()
			return toMaps(records), err
		},
		Get: func(id string) (map[string]interface{}, bool, error) {
			records, err := h.store.GetTasks()
			if err != nil {
				return nil, false, err
			}
			for _, r := range records {
				if r.ID == id {
					return toMap(r), true, nil
				}
			}
			return nil, false, nil
		},
		Create: func(data map[string]interface{}) error {
			records, err := h.store.GetTasks()
			if err != nil {
				return err
			}
			t := filestore.Task{}
			fromMap(data, &t)
			t.ID = genID("task", len(records))
			t.CreatedAt = now()
			t.UpdatedAt = now()
			records = append(records, t)
			return h.store.SaveTasks(records)
		},
		Update: func(id string, data map[string]interface{}) error {
			records, err := h.store.GetTasks()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					fromMap(data, &records[i])
					records[i].ID = id
					records[i].UpdatedAt = now()
					return h.store.SaveTasks(records)
				}
			}
			return fmt.Errorf("task not found: %s", id)
		},
		Delete: func(id string) error {
			records, err := h.store.GetTasks()
			if err != nil {
				return err
			}
			for i, r := range records {
				if r.ID == id {
					records = append(records[:i], records[i+1:]...)
					return h.store.SaveTasks(records)
				}
			}
			return fmt.Errorf("task not found: %s", id)
		},
	}
}

// ──────────────────────────────────────────────
// HTTP Handlers
// ──────────────────────────────────────────────

// List returns all records for a table.
func (h *DatabaseHandler) List(c *gin.Context) {
	table := c.Param("table")
	ops, ok := h.registry[table]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown table: " + table})
		return
	}
	records, err := ops.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if records == nil {
		records = []map[string]interface{}{}
	}
	c.JSON(http.StatusOK, records)
}

// Get returns a single record by ID.
func (h *DatabaseHandler) Get(c *gin.Context) {
	table := c.Param("table")
	id := c.Param("id")
	ops, ok := h.registry[table]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown table: " + table})
		return
	}
	record, found, err := ops.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
		return
	}
	c.JSON(http.StatusOK, record)
}

// Create adds a new record.
func (h *DatabaseHandler) Create(c *gin.Context) {
	table := c.Param("table")
	ops, ok := h.registry[table]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown table: " + table})
		return
	}
	var data map[string]interface{}
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ops.Create(data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

// Update modifies an existing record.
func (h *DatabaseHandler) Update(c *gin.Context) {
	table := c.Param("table")
	id := c.Param("id")
	ops, ok := h.registry[table]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown table: " + table})
		return
	}
	var data map[string]interface{}
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ops.Update(id, data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// Delete removes a record.
func (h *DatabaseHandler) Delete(c *gin.Context) {
	table := c.Param("table")
	id := c.Param("id")
	ops, ok := h.registry[table]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown table: " + table})
		return
	}
	if err := ops.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// Tables returns the list of available table names.
func (h *DatabaseHandler) Tables(c *gin.Context) {
	names := make([]string, 0, len(h.registry))
	// Return in a fixed order
	for _, name := range TableNames {
		if _, ok := h.registry[name]; ok {
			names = append(names, name)
		}
	}
	c.JSON(http.StatusOK, names)
}

// RegisterRoutes mounts all database routes on the given group.
func (h *DatabaseHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/tables", h.Tables)
	r.GET("/:table", h.List)
	r.GET("/:table/:id", h.Get)
	r.POST("/:table", h.Create)
	r.PUT("/:table/:id", h.Update)
	r.DELETE("/:table/:id", h.Delete)
}

// ──────────────────────────────────────────────
// Helpers
// ──────────────────────────────────────────────

func toMap(v interface{}) map[string]interface{} {
	b, _ := json.Marshal(v)
	var m map[string]interface{}
	json.Unmarshal(b, &m)
	return m
}

func toMaps[T any](records []T) []map[string]interface{} {
	result := make([]map[string]interface{}, len(records))
	for i, r := range records {
		result[i] = toMap(r)
	}
	return result
}

func fromMap(m map[string]interface{}, target interface{}) {
	b, _ := json.Marshal(m)
	json.Unmarshal(b, target)
}

func genID(prefix string, count int) string {
	return fmt.Sprintf("%s-%03d", prefix, count+1)
}

func now() string {
	// Use local timezone for Chinese brand
	loc, _ := time.LoadLocation("Asia/Shanghai")
	if loc == nil {
		loc = time.Local
	}
	return time.Now().In(loc).Format("2006-01-02T15:04:05Z07:00")
}

// ──────────────────────────────────────────────
// Table label helpers (for UI display)
// ──────────────────────────────────────────────

var TableLabels = map[string]string{
	"brand":         "Brand 品牌",
	"brand-tone":    "  └ 品牌语调",
	"brand-values":  "  └ 品牌价值观",
	"brand-keywords":  "  └ 关键词",
	"brand-forbidden": "  └ 禁用话术",
	"products":      "Products 产品",
	"persona":       "Persona 用户画像",
	"pain":          "Pain 痛点",
	"evidence":      "Evidence 科学证据",
	"content":       "Content 内容",
	"assets":        "Assets 素材",
	"tasks":         "Tasks 任务",
}

var TableNames = []string{"brand", "brand-tone", "brand-values", "brand-keywords", "brand-forbidden", "products", "persona", "pain", "evidence", "content", "assets", "tasks"}

// FieldLabels returns human-readable labels for fields of a given table.
var FieldLabels = map[string]map[string]string{
	"brand": {
		"id": "ID", "name": "英文名称", "nameCN": "中文名称", "mission": "使命", "vision": "愿景",
		"slogan": "口号", "logoConcept": "Logo设计理念", "logo": "Logo路径", "tone": "品牌语调",
		"values": "品牌价值观", "forbiddenPhrases": "禁用话术", "keywords": "关键词",
		"createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"brand-tone": {
		"id": "ID", "brandId": "品牌ID", "content": "语调描述",
		"createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"brand-values": {
		"id": "ID", "brandId": "品牌ID", "value": "价值观", "sortOrder": "排序",
		"createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"brand-keywords": {
		"id": "ID", "brandId": "品牌ID", "content": "关键词",
		"createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"brand-forbidden": {
		"id": "ID", "brandId": "品牌ID", "content": "禁用话术",
		"createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"products": {
		"id": "ID", "category": "产品线", "categoryEN": "产品线(EN)", "name": "产品名称", "variant": "型号/变体",
		"usage": "用途", "targetUsers": "目标用户",
		"specifications": "规格", "supplier": "供应商", "cost": "成本",
		"status": "状态", "createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"persona": {
		"id": "ID", "name": "姓名", "age": "年龄", "traits": "特征",
		"problems": "问题", "scenarios": "场景", "createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"pain": {
		"id": "ID", "description": "痛点描述", "why": "原因",
		"productId": "关联产品ID", "productName": "关联产品",
		"videoId": "视频ID", "experimentId": "实验ID",
		"createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"evidence": {
		"id": "ID", "topic": "主题", "description": "描述", "source": "来源",
		"sourceType": "来源类型", "sourceUrl": "来源链接", "keyFinding": "核心结论",
		"createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"content": {
		"id": "ID", "type": "类型", "topic": "主题", "outline": "大纲",
		"formats": "格式", "painId": "关联痛点", "evidenceId": "关联证据",
		"productId": "关联产品", "status": "状态",
		"createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"assets": {
		"id": "ID", "name": "名称", "type": "类型", "format": "格式",
		"filePath": "文件路径", "description": "描述", "tags": "标签",
		"productId": "关联产品", "createdAt": "创建时间", "updatedAt": "更新时间",
	},
	"tasks": {
		"id": "ID", "name": "任务名", "description": "描述",
		"productId": "关联产品ID", "productName": "关联产品",
		"assignee": "负责人", "deadline": "截止日期", "status": "状态",
		"notes": "备注", "createdAt": "创建时间", "updatedAt": "更新时间",
	},
}

// TableFieldOrder returns fields in display order for each table.
var TableFieldOrder = map[string][]string{
	"brand":    {"id", "name", "nameCN", "mission", "vision", "slogan", "logoConcept", "logo", "tone", "values", "keywords", "forbiddenPhrases", "createdAt", "updatedAt"},
	"brand-tone":    {"id", "brandId", "content", "createdAt", "updatedAt"},
	"brand-values":  {"id", "brandId", "value", "sortOrder", "createdAt", "updatedAt"},
	"brand-keywords":  {"id", "brandId", "content", "createdAt", "updatedAt"},
	"brand-forbidden": {"id", "brandId", "content", "createdAt", "updatedAt"},
	"products": {"id", "category", "categoryEN", "name", "variant", "usage", "targetUsers", "specifications", "supplier", "cost", "status", "createdAt", "updatedAt"},
	"persona":  {"id", "name", "age", "traits", "problems", "scenarios", "createdAt", "updatedAt"},
	"pain":     {"id", "description", "why", "productId", "productName", "videoId", "experimentId", "createdAt", "updatedAt"},
	"evidence": {"id", "topic", "description", "keyFinding", "source", "sourceType", "sourceUrl", "createdAt", "updatedAt"},
	"content":  {"id", "type", "topic", "outline", "formats", "painId", "evidenceId", "productId", "status", "createdAt", "updatedAt"},
	"assets":   {"id", "name", "type", "format", "filePath", "description", "tags", "productId", "createdAt", "updatedAt"},
	"tasks":    {"id", "name", "description", "productId", "productName", "assignee", "deadline", "status", "notes", "createdAt", "updatedAt"},
}

// FieldTypes returns the form input type hints for each field.
var FieldTypes = map[string]string{
	"id": "text", "name": "text", "mission": "textarea", "vision": "textarea",
	"slogan": "text", "logo": "text", "tone": "textarea",
	"forbiddenPhrases": "array", "keywords": "array",
	"usage": "textarea", "targetUsers": "array", "specifications": "text",
	"supplier": "text", "cost": "number", "status": "text", "age": "number",
	"traits": "array", "problems": "array", "scenarios": "array",
	"description": "textarea", "why": "textarea",
	"productId": "text", "productName": "text", "videoId": "text", "experimentId": "text",
	"topic": "text", "type": "text", "outline": "textarea",
	"source": "textarea", "sourceType": "text", "sourceUrl": "text",
	"keyFinding": "textarea", "formats": "array",
	"painId": "text", "evidenceId": "text",
	"format": "text", "filePath": "text", "tags": "array",
	"assignee": "text", "deadline": "date", "notes": "textarea",
	"createdAt": "datetime", "updatedAt": "datetime",
}

// TableMeta returns label + human-readable field info for a table.
func TableMeta(table string) (label string, fields []string, labels map[string]string, types map[string]string) {
	label = TableLabels[table]
	fields = TableFieldOrder[table]
	labels = FieldLabels[table]
	types = FieldTypes
	return
}

// SanitizeTableName ensures the table name is valid.
func SanitizeTableName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, valid := range TableNames {
		if name == valid {
			return name
		}
	}
	return ""
}
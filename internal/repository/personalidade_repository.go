package repository

import (
	"github.com/Seasky89/go-rest-api/internal/model"
	"gorm.io/gorm"
)

type PersonalidadeRepository struct {
	db *gorm.DB
}

func NewPersonalidadeRepository(db *gorm.DB) *PersonalidadeRepository {
	return &PersonalidadeRepository{db: db}
}

func (r *PersonalidadeRepository) FindAll() ([]model.Personalidade, error) {
	var p []model.Personalidade
	err := r.db.Find(&p).Error
	return p, err
}

func (r *PersonalidadeRepository) FindByID(id int) (*model.Personalidade, error) {
	var p model.Personalidade
	err := r.db.First(&p, id).Error
	return &p, err
}

func (r *PersonalidadeRepository) Create(p model.Personalidade) (*model.Personalidade, error) {
	err := r.db.Create(&p).Error
	return &p, err
}

func (r *PersonalidadeRepository) Delete(p *model.Personalidade) error {
	return r.db.Delete(p).Error
}

func (r *PersonalidadeRepository) Update(p *model.Personalidade) error {
	return r.db.Save(p).Error
}

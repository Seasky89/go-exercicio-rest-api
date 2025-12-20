package service

import (
	"errors"
	"strings"

	"github.com/Seasky89/go-rest-api/internal/model"
	"github.com/Seasky89/go-rest-api/internal/repository"
)

type PersonalidadeService struct {
	repo *repository.PersonalidadeRepository
}

var (
	ErrNotFound        = errors.New("personalidade não encontrada")
	ErrNomeObrigatorio = errors.New("nome é obrigatório")
	ErrHistoriaCurta   = errors.New("história muito curta")
)

func NewPersonalidadeService(repo *repository.PersonalidadeRepository) *PersonalidadeService {
	return &PersonalidadeService{repo: repo}
}

func (s *PersonalidadeService) Listar() ([]model.Personalidade, error) {
	return s.repo.FindAll()
}

func (s *PersonalidadeService) BuscarPorID(id int) (*model.Personalidade, error) {
	return s.repo.FindByID(id)
}

func (s *PersonalidadeService) Criar(p model.Personalidade) (*model.Personalidade, error) {
	if err := validarPersonalidade(&p); err != nil {
		return nil, err
	}

	return s.repo.Create(p)
}

func (s *PersonalidadeService) Deletar(id int) (*model.Personalidade, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrNotFound
	}

	if err := s.repo.Delete(p); err != nil {
		return nil, err
	}

	return p, nil
}

func (s *PersonalidadeService) Atualizar(id int, data model.Personalidade) (*model.Personalidade, error) {
	if err := validarPersonalidade(&data); err != nil {
		return nil, err
	}

	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrNotFound
	}

	p.Nome = data.Nome
	p.Historia = data.Historia

	if err := s.repo.Update(p); err != nil {
		return nil, err
	}

	return p, nil
}

func validarPersonalidade(p *model.Personalidade) error {
	p.Nome = strings.TrimSpace(p.Nome)
	p.Historia = strings.TrimSpace(p.Historia)

	if p.Nome == "" {
		return ErrNomeObrigatorio
	}
	if p.Historia != "" && len(p.Historia) < 10 {
		return ErrHistoriaCurta
	}
	return nil
}

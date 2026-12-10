package models

import (
	"time"
	"gorm.io/gorm" // <--- 1. ADICIONE ESTE IMPORT
)

type User struct {
	ID        uint      `gorm:"primaryKey"`
	Username  string    `gorm:"unique;not null"`
	Password  string    `gorm:"column:password_hash;not null"`
	Email     string    `gorm:"size:255"`
	Role      string    `gorm:"default:'user';size:20"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type VM struct {
	ID        uint      `gorm:"primaryKey"`
	Hostname       string    `gorm:"size:255;not null;index"` // <--- Index
	Cluster        string    `gorm:"size:100;not null;index"` // <--- Index
	Wave           string    `gorm:"size:50;not null;index"`  // <--- Index
	Status         string    `gorm:"default:'PRE_CHECK';index"` // <--- Index
	Type           string    `gorm:"size:10;default:'cold';index"` // cold ou warm
	LastNote  string    `gorm:"type:text"`
	EstimatedHours float64   `gorm:"default:0"` // Horas Previstas (Planejamento)
	ActualHours    float64   `gorm:"default:0"` // Horas Consumidas (Real)
	CreatedAt time.Time
	UpdatedAt time.Time 
}

type VMHistory struct {
	ID              uint `gorm:"primaryKey"`
	VMID            uint
	VM              VM   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	UserID          uint
	User            User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	OldStatus       string
	NewStatus       string
	Note            string
	DurationSeconds int64 // <--- NOVO: KPI (Tempo que ficou no status anterior)
	CreatedAt       time.Time
}

type Incident struct {
	ID          uint      `gorm:"primaryKey"`
	VMID        uint      `gorm:"not null"` // Qual VM deu problema?
	VM          VM        `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	UserID      uint      `gorm:"not null"` // Quem reportou?
	User        User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	
	Category	string	  `json:"category"`

	Severity    string    `gorm:"size:20;not null"` // CRITICAL, HIGH, MEDIUM, LOW
	Description string    `gorm:"type:text;not null"`
	IsOpen      bool      `gorm:"default:true"`     // Aberto ou Resolvido?
	
	CreatedAt   time.Time
	ResolvedAt  *time.Time // Ponteiro para aceitar NULL
	UpdatedAt   time.Time // GORM gerencia isso automaticamente
	KnownProblemID *uint         `gorm:"index"` 
	KnownProblem   *KnownProblem `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	ResolutionNotes string `gorm:"type:text"`
}

type IncidentHistory struct {
	ID           uint      `gorm:"primaryKey"`
	IncidentID   uint      `gorm:"not null;index"`
	Incident     Incident  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	UserID       uint      `gorm:"not null"` // Quem alterou
	User         User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	ChangeType   string    `gorm:"size:50"` // Ex: "EDIT", "RESOLVE", "REOPEN"
	OldValue     string    `gorm:"type:text"`
	NewValue     string    `gorm:"type:text"`
	CreatedAt    time.Time
}

// ADICIONAR: Catálogo de Problemas Conhecidos
type KnownProblem struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"not null" json:"title"`
	Severity    string         `json:"severity"`                     // LOW, MEDIUM, HIGH, CRITICAL
	Description string         `gorm:"type:text" json:"description"` // Detalhes do erro
	Workaround  string         `gorm:"type:text" json:"workaround"`  // Solução passo a passo
	AffectedVM  string         `json:"affected_vm"`                  // Ex: "bastion-01" ou "Todas Linux"
	SupportCase string         `json:"support_case"`                 // Link para chamado/artigo de suporte

	CreatedByID uint `json:"created_by_id"`
	CreatedBy   User `gorm:"foreignKey:CreatedByID" json:"created_by"`

	UpdatedByID uint `json:"updated_by_id"`
	UpdatedBy   User `gorm:"foreignKey:UpdatedByID" json:"updated_by"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"` // Soft Delete
}

// KnownProblemHistory - Auditoria de alterações na KB
type KnownProblemHistory struct {
	ID             uint         `gorm:"primaryKey"`
	KnownProblemID uint         `gorm:"index"`
	UserID         uint         `gorm:"index"`
	User           User         `gorm:"foreignKey:UserID"`
	ChangeType     string       // CREATE, UPDATE
	Note           string       // Resumo do que mudou (opcional)
	CreatedAt      time.Time
}

type TimelineItem struct {
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Desc      string    `json:"desc"`
	User      string    `json:"user"`
	Date      time.Time `json:"date"`
	Color     string    `json:"color"`
	Icon      string    `json:"icon"`
	Duration  string    `json:"duration"`
}

// AppConfig armazena configurações globais do sistema (GDrive, etc)
type AppConfig struct {
	Key   string `gorm:"primaryKey;size:100"`
	Value string `gorm:"type:text"`
}

// Struct auxiliar para verificar status do backup na Dashboard
type BackupStatus struct {
	LastRun time.Time
	Success bool
	Message string
}
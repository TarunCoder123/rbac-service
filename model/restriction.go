package model

type Category string
type Scope    string
type State    string

const (
    CategoryWhitelist   Category = "whitelist"
    CategoryMaintenance Category = "maintenance"
    CategoryBlacklist   Category = "blacklist"
    CategoryBlockLogin  Category = "blocklogin"

    ScopeIP        Scope = "ip"
    ScopeIPSubnet  Scope = "ip_subnet"
    ScopeCountry   Scope = "country"
    ScopeContinent Scope = "continent"
    ScopeAll       Scope = "all"

    StateEnabled  State = "enabled"
    StateDisabled State = "disabled"
)

type Restriction struct {
    BaseModel
    Category Category `gorm:"type:varchar(20);not null"`
    Scope    Scope    `gorm:"type:varchar(20);not null"`
    Value    string   `gorm:"type:varchar(64);not null"`
    Code     *int     `gorm:"type:int"`
    State    State    `gorm:"type:varchar(20);not null;default:'enabled'"`
}

func (Restriction) TableName() string { return "restrictions" }
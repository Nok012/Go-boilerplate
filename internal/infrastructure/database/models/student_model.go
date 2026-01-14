package models

type StudentModel struct {
	Id        int    `gorm:"column:id;primary_key;type:serial"`   // Primary key with serial type
	FirstName string `gorm:"column:first_name;type:varchar(255)"` // First name with varchar(255)
	LastName  string `gorm:"column:last_name;type:varchar(255)"`  // Last name with varchar(255)
	Email     string `gorm:"column:email;type:varchar(255)"`      // Email with varchar(255)
}

func (e *StudentModel) TableName() string {
	return "students"
}

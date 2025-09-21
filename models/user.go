package models

type User struct {
	UserID       uint   `json:"user_id" gorm:"column:user_id;primaryKey;autoIncrement"`
	Name         string `json:"name" gorm:"column:name;type:varchar(100);not null"`
	Password     string `json:"password" gorm:"column:password;type:varchar(255);not null"`
	PhoneNumber  string `json:"phone_number" gorm:"column:phone_number;type:varchar(20);unique;not null"`
	ProfileImage string `json:"profile_image,omitempty" gorm:"column:profile_image;type:varchar(255)"`
	GpsLocation  string `json:"gps_location,omitempty" gorm:"column:gps_location;type:varchar(100)"`
}

func (User) TableName() string { return "users" }

package database

import (
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func SetupDatabaseConnection() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// fallback สำหรับ local
		dsn = "mb68_66011212019:nqpf^)E3_^rG@tcp(202.28.34.203:3306)/mb68_66011212019?charset=utf8mb4&parseTime=True&loc=Local"
		//ชื่อผู้ใช้:รหัสผ่าน@tcp(ที่อยู่เซิร์ฟเวอร์:พอร์ต)/ชื่อฐานข้อมูล?charset=utf8mb4&parseTime=True&loc=Local
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	//mysql.Open(dsn) คือการระบุไดรเวอร์ฐานข้อมูล MySQL พร้อมกับข้อมูลการเชื่อมต่อที่เก็บในตัวแปร dsn
	if err != nil {
		return nil, err
		//ถ้ามีข้อผิดพลาดในการเชื่อมต่อฐานข้อมูล จะคืนค่า nil และข้อผิดพลาดนั้น
	}

	return db, nil
	//ถ้าการเชื่อมต่อสำเร็จ จะคืนค่า db ซึ่งเป็นตัวแทนการเชื่อมต่อฐานข้อมูล และ nil แทนที่ไม่มีข้อผิดพลาด
}

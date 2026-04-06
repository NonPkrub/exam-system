package infrastructure

import (
	"exam-app/domain/entity"
	"log"

	"gorm.io/gorm"
)

func SeedQuestions(db *gorm.DB) {
	var count int64
	db.Model(&entity.Question{}).Count(&count)
	if count > 0 {
		return // มีข้อมูลแล้ว ไม่ seed ซ้ำ
	}

	questions := []entity.Question{
		{
			Number:  1,
			Text:    "ภาษาที่ใช้เขียน Backend ของโปรเจกต์นี้คือข้อใด",
			Choice1: "Python",
			Choice2: "Go",
			Choice3: "Java",
			Choice4: "Ruby",
		},
		{
			Number:  2,
			Text:    "Framework ที่ใช้สร้าง REST API ชื่อว่าอะไร",
			Choice1: "Gin",
			Choice2: "Echo",
			Choice3: "Fiber",
			Choice4: "Chi",
		},
		{
			Number:  3,
			Text:    "ฐานข้อมูลที่ใช้ในโปรเจกต์นี้คือข้อใด",
			Choice1: "MySQL",
			Choice2: "MongoDB",
			Choice3: "SQLite",
			Choice4: "PostgreSQL",
		},
	}

	if err := db.Create(&questions).Error; err != nil {
		log.Printf("seed failed: %v", err)
		return
	}
	log.Printf("seeded %d questions", len(questions))
}

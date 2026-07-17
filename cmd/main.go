package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vaccinework-api/conf"
	"vaccinework-api/domain"
	"vaccinework-api/internal/dbconn"
	"vaccinework-api/routes"
)

// defaultScreeningQuestions are the fixed pre-vaccination screening
// questions, seeded idempotently on startup. Kept in sync with the text
// actually live in the `vaccinework` database (verified against the
// deployed server on 2026-07-17) so redeploys don't insert stale
// duplicates alongside these rows.
var defaultScreeningQuestions = []string{
	"มีประวัติแพ้ไก่หรือไข่ไก่อย่างรุนแรง",
	"เคยแพ้วัคซีนไข้หวัดใหญ่ หรือแพ้สารประกอบอื่นๆ ในวัคซีนอย่างรุนแรง",
	"กำลังมีไข้ หรือกำลังเจ็บป่วยเฉียบพลัน",
	"เพิ่งหายจากการเจ็บป่วยเฉียบพลันมาไม่เกิน 7 วัน",
	"เพิ่งมานอนรักษาตัวและออกจากโรงพยาบาล ไม่เกิน 14 วัน",
	"ยังมีโรคประจำตัวที่อาการกำเริบ (เช่น ใจสั่น เจ็บแน่นหน้าอก หอบเหนื่อย) หรือยังควบคุมอาการของโรคไม่ได้",
	"กำลังตั้งครรภ์ แต่มีอายุครรภ์น้อยกว่า 4 เดือน",
	"มีภาวะครรภ์เสี่ยงสูง หรือเคยมีภาวะแทรกซ้อนจากการตั้งครรภ์ (เช่น Toxic goiter, pre-eclampsia, eclampsia)",
}

func main() {
	config, err := conf.NewConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	log.Printf("config loaded: app=%s port=%s", config.APP_NAME, config.APP_PORT)

	db, err := dbconn.TryDBConnect(
		config.SERVICE_DB_USER,
		config.SERVICE_DB_PASS,
		config.SERVICE_DB_HOST,
		config.SERVICE_DB_PORT,
		config.SERVICE_DB_NAME,
	)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	// Schema is managed via migration/*.sql applied directly against MySQL,
	// not gorm.AutoMigrate — tables already exist in the `vaccinework` database.

	if err := seedScreeningQuestions(db); err != nil {
		log.Fatalf("seed screening questions: %v", err)
	}

	server := gin.Default()
	routes.RegisterRoutes(server, db)

	addr := fmt.Sprintf(":%s", config.APP_PORT)
	srv := &http.Server{Addr: addr, Handler: server}

	go func() {
		log.Printf("server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutdown signal received")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
	log.Println("server stopped")
}

// seedScreeningQuestions idempotently ensures the fixed set of
// pre-vaccination screening questions exists, keyed by question_text so
// re-running on every startup does not create duplicates. question_text is
// a TEXT column (no unique index possible without a key-length prefix), so
// this uses a find-then-create/update instead of an ON DUPLICATE KEY upsert.
func seedScreeningQuestions(db *gorm.DB) error {
	for i, text := range defaultScreeningQuestions {
		var existing domain.ScreeningQuestion
		err := db.Where("question_text = ?", text).First(&existing).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			q := domain.ScreeningQuestion{
				QuestionText: text,
				IsActive:     true,
				DisplayOrder: i + 1,
				CreatedBy:    "system",
			}
			if err := db.Create(&q).Error; err != nil {
				return fmt.Errorf("seed question %q: %w", text, err)
			}
		case err != nil:
			return fmt.Errorf("check question %q: %w", text, err)
		default:
			existing.DisplayOrder = i + 1
			existing.IsActive = true
			if err := db.Save(&existing).Error; err != nil {
				return fmt.Errorf("update question %q: %w", text, err)
			}
		}
	}
	return nil
}

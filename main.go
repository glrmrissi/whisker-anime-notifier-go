package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type JobData struct {
	Subject   string `json:"subject"`
	Message   string `json:"message"`
	Recipient string `json:"recipient"`
}

type Job struct {
	Name string  `json:"name"`
	Data JobData `json:"data"`
}

var (
	REDIS_ADDR = getEnv("REDIS_ADDR", "localhost:6379")
	SMTP_HOST  = getEnv("SMTP_HOST", "smtp.ethereal.email")
	SMTP_PORT  = getEnv("SMTP_PORT", "587")
	SMTP_USER  = getEnv("SMTP_USER", "wendy13@ethereal.email")
	SMTP_PASS  = getEnv("SMTP_PASS", "wqmFPD1kGEFtyCHEvr")
	QUEUE_NAME = getEnv("QUEUE_NAME", "notifier-router-queue")
)

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func sendEmail(to, subject, body string) error {
	port, _ := strconv.Atoi(SMTP_PORT)
	addr := fmt.Sprintf("%s:%d", SMTP_HOST, port)

	auth := smtp.PlainAuth("", SMTP_USER, SMTP_PASS, SMTP_HOST)

	msg := []byte(fmt.Sprintf(
		"To: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		to, subject, body,
	))

	return smtp.SendMail(addr, auth, SMTP_USER, []string{to}, msg)
}

func processJob(raw map[string]string) {
	dataRaw, ok := raw["data"]
	if !ok {
		log.Println("job has no data field, skipping")
		return
	}

	var jobData JobData
	if err := json.Unmarshal([]byte(dataRaw), &jobData); err != nil {
		log.Printf("failed to parse job data: %v\n", err)
		return
	}

	log.Printf("sending email to %s — subject: %s\n", jobData.Recipient, jobData.Subject)

	if err := sendEmail(jobData.Recipient, jobData.Subject, jobData.Message); err != nil {
		log.Printf("failed to send email: %v\n", err)
		return
	}

	log.Printf("email sent successfully to %s\n", jobData.Recipient)
}

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: REDIS_ADDR,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}

	log.Printf("connected to Redis at %s\n", REDIS_ADDR)
	log.Printf("watching queue: bull:%s\n", QUEUE_NAME)

	waitKey := fmt.Sprintf("bull:%s:wait", QUEUE_NAME)

	for {
		result, err := rdb.BRPopLPush(ctx, waitKey, waitKey+":processing", 5*time.Second).Result()
		if err == redis.Nil {
			continue
		}
		if err != nil {
			log.Printf("redis error: %v\n", err)
			time.Sleep(2 * time.Second)
			continue
		}

		jobKey := fmt.Sprintf("bull:%s:%s", QUEUE_NAME, result)
		raw, err := rdb.HGetAll(ctx, jobKey).Result()
		if err != nil {
			log.Printf("failed to fetch job %s: %v\n", result, err)
			continue
		}

		go processJob(raw)
	}
}

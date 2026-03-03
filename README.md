# Whisker Anime — Notifier

Standalone email processor service written in Go. This microservice consumes messages from Redis queues and dispatches transactional emails for the Whisker Anime platform.

## Technologies

- Go
- Redis

## Features

- Asynchronous processing of email notifications via Redis queues
- Delivery of transactional emails
- New login security alerts
- Password recovery emails
- Notifications for logins from unknown IP addresses
- Integration with the main NestJS backend through queue messages

## How to Run

### Prerequisites
- Go 1.21 or higher
- Redis server running
- Valid SMTP credentials

### Installation

```bash
git clone https://github.com/glrmrissi/whisker-anime-notifier-go.git

cd whisker-anime-notifier-go

go mod tidy
```
### Configuration
Create a .env file based on the example:
```bash 
cp .env.example .env
```
Running
```bash
go run main.go
```
The service will start consuming the email queue and processing notifications.
Environment Variables

```bash
REDIS_URL - Redis connection URL
EMAIL_HOST - SMTP server
EMAIL_PORT - SMTP port
EMAIL_USER - SMTP username
EMAIL_PASS - SMTP password
FROM_EMAIL - Sender email address
```

Related Repositories

Backend: https://github.com/glrmrissi/whisker-anime-backend-client
Frontend: https://github.com/glrmrissi/whisker-anime-frontend-client

About the Project
Microservice responsible for sending all email notifications of the Whisker Anime platform. Built in Go with focus on performance and asynchronous processing using Redis queues.
Developed by: Guilherme Rissi
Status: In development

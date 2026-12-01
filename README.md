SHORTY

Allows users to convert long URLs into short links and automatically redirect users to the original URL

FEATURES:

-Create short URLs

-Redirect users to original URls

-Store URLs in PostgreSQL

-Generate unique short codes

-Health check endpoint

-Rest API

TECH STACK:

-Go - backend development

-PostgreSQL - data base

-pgx - PostgreSQL driver and connection pool

-DockerCompose - database containerization

-godotenv - enviroment configuration

ARCHITECTURE:

Handler -> Service -> Repository -> PostgreSQL

API ENDPOINTS:

POST /shorten   \\create a short Url

GET /{shortCode}   \\redirect to the original URL

GET /health    \\check server status

GET START:

REQUIREMENTS:

-GO

-Docker

-Docker Compose

1. Clone the repository

git clone https://github.com/kriostaz1s/shorty.git

cd shorty

2. Configure environment variables

Copy .env.example .env

3. Start PostgreSQL

docker compose up -d

4. Run the application

go run ./cmd/app
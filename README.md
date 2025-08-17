# go-sms-verify

A simple Go service for SMS verification.

## API Overview

This service provides endpoints to send and verify SMS-based OTP codes using Twilio.

### Endpoints

#### 1. Send OTP
**POST** `/opt`

**Request Body:**
```json
{
   "phone_number": "+1234567890"
}
```

**Response:**
- 202 Accepted, message: "OTP sent successfully" on success
- 4xx/5xx on error

#### 2. Verify OTP
**POST** `/verifyOpt`

**Request Body:**
```json
{
   "user": {
      "phone_number": "+1234567890"
   },
   "code": "123456"
}
```

**Response:**
- 202 Accepted, message: "OTP verified successfully" on success
- 4xx/5xx on error

### How it works
- The `/opt` endpoint sends an OTP code to the provided phone number.
- The `/verifyOpt` endpoint verifies the OTP code for the given phone number.

## Features

## Getting Started

### Prerequisites
- Go 1.18 or newer

### Setup
1. Clone the repository:
   ```sh
git clone <repo-url>
cd go-sms-verify
   ```
2. Copy the example environment file and edit as needed:
   ```sh
cp cmd/env.example cmd/.env
   ```
3. Install dependencies:
   ```sh
go mod tidy
   ```
4. Run the service:
   ```sh
go run cmd/main.go
   ```

## Project Structure
- `api/` - API handlers, routes, services
- `cmd/` - Main entry point, environment files
- `data/` - Data models

## Environment Variables
See `cmd/env.example` for required variables.

## License
MIT

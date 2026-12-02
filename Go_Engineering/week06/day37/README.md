# Day 37: Context-Aware HTTP Requests in Go

## Overview
This project demonstrates how to use Go's context package to manage HTTP requests, enforce request timeouts, handle cancellations, and retrieve employee information from an external API.

## Project Name
Employee HTTP Request Manager

## Features
- Sends HTTP GET requests using Go's net/http package.
- Uses context.WithTimeout() to control request duration.
- Retrieves employee information from an external API.
- Reads HTTP response bodies using io.ReadAll().
- Validates HTTP response status codes.
- Handles request timeouts and cancellations.
- Displays meaningful HTTP error messages.

## Technologies Used
- Go
- Context Package
- net/http Package
- io Package
- JSON API

## API Endpoint
https://jsonplaceholder.typicode.com/users/1

## Key Concepts Learned
1. Creating HTTP requests with http.NewRequestWithContext().
2. Using context.WithTimeout() to limit request duration.
3. Sending HTTP requests with http.Client.
4. Reading response bodies with io.ReadAll().
5. Checking HTTP status codes.
6. Handling context.DeadlineExceeded.
7. Handling context.Canceled.
8. Closing HTTP response bodies with defer.

## How to Run

```bash
go run .
```

## Testing
The application was tested with:
- A successful HTTP GET request.
- A simulated delayed HTTP response.
- A two-second timeout against a five-second server delay.
- HTTP status code validation.
- Context timeout error handling.

## Conclusion
Day 37 provided practical experience using Go contexts with HTTP requests. I learned how to control request lifetimes, prevent applications from waiting indefinitely, retrieve API responses, and handle timeout and cancellation errors.

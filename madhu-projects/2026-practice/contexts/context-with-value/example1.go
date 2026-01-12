package main

import (
	"context"
	"fmt"
)

func main() {
	// Create context with user info
	ctx := context.WithValue(context.Background(), "userID", "123")
	ctx = context.WithValue(ctx, "role", "admin")

	// Pass to handler
	handleRequest(ctx)
}

func handleRequest(ctx context.Context) {
	// Get values out
	userID := ctx.Value("userID")
	role := ctx.Value("role")

	fmt.Println("User ID:", userID)
	fmt.Println("Role:", role)

	// Pass to another function
	checkPermissions(ctx)
}

func checkPermissions(ctx context.Context) {
	role := ctx.Value("role")

	if role == "admin" {
		fmt.Println("Access granted")
	} else {
		fmt.Println("Access denied")
	}
}

// Use when: Pass request-scoped data (user ID, request ID, etc.)

// Output
/*
User ID: 123
Role: admin
Access granted
*/

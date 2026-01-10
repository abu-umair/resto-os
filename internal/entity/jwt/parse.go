package jwt

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func ParseTokenFromContext(ctx context.Context) (string, error) {

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "Unauthenticated")
	}

	bearerToken, ok := md["authorization"]
	if !ok {
		return "", status.Error(codes.Unauthenticated, "Unauthenticated")
	}

	if len(bearerToken) == 0 {
		return "", status.Error(codes.Unauthenticated, "Unauthenticated")
	}

	// Bearer qkfqkfqkqwkfqwkq...
	tokenSplit := strings.Split(bearerToken[0], " ")

	if len(tokenSplit) != 2 {
		return "", status.Error(codes.Unauthenticated, "Unauthenticated")
	}

	if tokenSplit[0] != "Bearer" {
		return "", status.Error(codes.Unauthenticated, "Unauthenticated")
	}

	jwtToken := tokenSplit[1]
}

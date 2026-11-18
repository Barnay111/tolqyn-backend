package kz.eventhub.auth.dto;

import kz.eventhub.user.UserRole;

import java.util.Set;
import java.util.UUID;

public record AuthResponse(
        String accessToken,
        String refreshToken,
        String tokenType,
        UUID userId,
        String email,
        String fullName,
        Set<UserRole> roles
) {
    public AuthResponse(String accessToken, String refreshToken, UUID userId, String email, String fullName, Set<UserRole> roles) {
        this(accessToken, refreshToken, "Bearer", userId, email, fullName, roles);
    }
}

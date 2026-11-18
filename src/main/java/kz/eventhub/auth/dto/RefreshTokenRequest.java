package kz.eventhub.auth.dto;

import jakarta.validation.constraints.NotBlank;

public record RefreshTokenRequest(
        @NotBlank(message = "Refresh token не должен быть пустым")
        String refreshToken
) {
}

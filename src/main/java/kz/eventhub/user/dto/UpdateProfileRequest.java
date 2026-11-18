package kz.eventhub.user.dto;

import jakarta.validation.constraints.Size;

import java.util.UUID;

public record UpdateProfileRequest(
        @Size(max = 150, message = "Максимальная длина имени 150 символов")
        String fullName,

        UUID cityId,

        @Size(max = 10, message = "Код языка не должен превышать 10 символов")
        String preferredLanguage
) {
}

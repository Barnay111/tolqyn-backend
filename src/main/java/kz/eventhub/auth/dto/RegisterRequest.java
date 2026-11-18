package kz.eventhub.auth.dto;

import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

import java.util.UUID;

public record RegisterRequest(
        @NotBlank(message = "Email не должен быть пустым")
        @Email(message = "Некорректный формат email")
        String email,

        @NotBlank(message = "Пароль не должен быть пустым")
        @Size(min = 6, max = 100, message = "Длина пароля должна быть от 6 до 100 символов")
        String password,

        @NotBlank(message = "Полное имя не должно быть пустым")
        @Size(max = 150, message = "Максимальная длина имени 150 символов")
        String fullName,

        UUID cityId,

        String preferredLanguage
) {
}

package kz.eventhub.organization.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record CreateOrganizationRequest(
        @NotBlank(message = "Название организации обязательное")
        @Size(max = 250, message = "Название не должно превышать 250 символов")
        String name,

        @NotBlank(message = "Описание организации обязательное")
        String description,

        String contacts
) {
}

package kz.eventhub.event.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record PerformerDto(
        @NotBlank(message = "{validation.performer.name.required}")
        @Size(max = 200, message = "{validation.performer.name.size}")
        String name,

        @Size(max = 100, message = "{validation.performer.role.size}")
        String role,

        @Size(max = 5000, message = "{validation.performer.description.size}")
        String description,

        @Size(max = 1000, message = "{validation.performer.image_url.size}")
        String imageUrl
) {
}

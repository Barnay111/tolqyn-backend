package kz.eventhub.category.dto;

import java.util.UUID;

public record CategoryResponse(
        UUID id,
        String name,
        String code,
        String description
) {
}

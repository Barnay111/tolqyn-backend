package kz.eventhub.tag.dto;

import java.util.UUID;

public record TagResponse(
        UUID id,
        String name
) {
}

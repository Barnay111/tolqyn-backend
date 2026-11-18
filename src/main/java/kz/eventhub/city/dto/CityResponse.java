package kz.eventhub.city.dto;

import java.util.UUID;

public record CityResponse(
        UUID id,
        String name,
        String code
) {
}

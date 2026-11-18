package kz.eventhub.user.dto;

import kz.eventhub.city.dto.CityResponse;
import kz.eventhub.user.UserRole;
import kz.eventhub.user.UserStatus;

import java.time.Instant;
import java.util.Set;
import java.util.UUID;

public record UserProfileResponse(
        UUID id,
        String email,
        String fullName,
        CityResponse city,
        String preferredLanguage,
        UserStatus status,
        Set<UserRole> roles,
        Instant createdAt
) {
}

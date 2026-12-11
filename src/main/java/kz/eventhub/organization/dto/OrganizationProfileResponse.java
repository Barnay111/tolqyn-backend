package kz.eventhub.organization.dto;

import java.util.UUID;

/** Public card of a verified organization, shown to app users who tap the organizer of an event. */
public record OrganizationProfileResponse(
        UUID id,
        String name,
        String description,
        String contacts,
        long publishedEventsCount
) {
}

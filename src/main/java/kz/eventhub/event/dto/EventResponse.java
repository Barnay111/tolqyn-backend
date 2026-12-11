package kz.eventhub.event.dto;

import kz.eventhub.category.dto.CategoryResponse;
import kz.eventhub.city.dto.CityResponse;
import kz.eventhub.event.EventFormat;
import kz.eventhub.event.EventStatus;
import kz.eventhub.event.PublicationStatus;
import kz.eventhub.event.TargetAudience;
import kz.eventhub.organization.dto.OrganizationResponse;
import kz.eventhub.tag.dto.TagResponse;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.List;
import java.util.Set;
import java.util.UUID;

public record EventResponse(
        UUID id,
        String title,
        String description,
        Instant startAt,
        Instant endAt,
        Instant registrationDeadline,
        CityResponse city,
        OrganizationResponse organization,
        String location,
        EventFormat format,
        BigDecimal price,
        String currency,
        boolean isFree,
        boolean hasCertificate,
        boolean hasPrizes,
        PublicationStatus publicationStatus,
        EventStatus eventStatus,
        String sourceUrl,
        String rejectionReason,
        List<CategoryResponse> categories,
        List<TagResponse> tags,
        Set<TargetAudience> targetAudiences,
        List<PerformerDto> performers,
        UUID createdById,
        Instant createdAt,
        Instant publishedAt
) {
}

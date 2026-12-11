package kz.eventhub.event.dto;

import jakarta.validation.Valid;
import jakarta.validation.constraints.PositiveOrZero;
import jakarta.validation.constraints.Size;
import kz.eventhub.event.EventFormat;
import kz.eventhub.event.TargetAudience;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.List;
import java.util.Set;
import java.util.UUID;

public record UpdateEventRequest(
        @Size(max = 250, message = "{validation.event.title.size}")
        String title,

        String description,

        Instant startAt,

        Instant endAt,

        Instant registrationDeadline,

        UUID cityId,

        @Size(max = 500, message = "{validation.event.location.size}")
        String location,

        EventFormat format,

        @PositiveOrZero(message = "{validation.event.price.positive_or_zero}")
        BigDecimal price,

        @Size(min = 3, max = 10, message = "{validation.event.currency.size}")
        String currency,

        Boolean isFree,

        Boolean hasCertificate,

        Boolean hasPrizes,

        @Size(max = 1000, message = "{validation.event.source_url.size}")
        String sourceUrl,

        Set<UUID> categoryIds,

        Set<UUID> tagIds,

        Set<TargetAudience> targetAudiences,

        @Size(max = 30, message = "{validation.event.performers.size}")
        List<@Valid PerformerDto> performers
) {
}

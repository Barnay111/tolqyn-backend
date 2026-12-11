package kz.eventhub.event.dto;

import jakarta.validation.Valid;
import jakarta.validation.constraints.Future;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.PositiveOrZero;
import jakarta.validation.constraints.Size;
import kz.eventhub.event.EventFormat;
import kz.eventhub.event.TargetAudience;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.List;
import java.util.Set;
import java.util.UUID;

public record CreateEventRequest(
        @NotBlank(message = "{validation.event.title.required}")
        @Size(max = 250, message = "{validation.event.title.size}")
        String title,

        @NotBlank(message = "{validation.event.description.required}")
        String description,

        @NotNull(message = "{validation.event.start_at.required}")
        Instant startAt,

        @NotNull(message = "{validation.event.end_at.required}")
        Instant endAt,

        Instant registrationDeadline,

        @NotNull(message = "{validation.event.city_id.required}")
        UUID cityId,

        UUID organizationId,

        @Size(max = 500, message = "{validation.event.location.size}")
        String location,

        @NotNull(message = "{validation.event.format.required}")
        EventFormat format,

        @PositiveOrZero(message = "{validation.event.price.positive_or_zero}")
        BigDecimal price,

        String currency,

        Boolean isFree,

        Boolean hasCertificate,

        Boolean hasPrizes,

        String sourceUrl,

        Set<UUID> categoryIds,

        Set<UUID> tagIds,

        Set<TargetAudience> targetAudiences,

        @Size(max = 30, message = "{validation.event.performers.size}")
        List<@Valid PerformerDto> performers
) {
}

package kz.eventhub.event;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.tags.Tag;
import kz.eventhub.common.response.ApiResponse;
import kz.eventhub.common.response.PageResponse;
import kz.eventhub.event.dto.EventResponse;
import kz.eventhub.event.dto.EventSummaryResponse;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.domain.Sort;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

import java.time.Instant;
import java.util.UUID;

@Tag(name = "Events Public Feed", description = "Публичная лента, поиск и фильтрация мероприятий")
@RestController
@RequestMapping("/api/v1/events")
public class EventController {

    private final EventService eventService;

    public EventController(EventService eventService) {
        this.eventService = eventService;
    }

    @Operation(summary = "Получить публичную ленту мероприятий с фильтрацией и пагинацией")
    @GetMapping
    public ApiResponse<PageResponse<EventSummaryResponse>> getPublicFeed(
            @RequestParam(required = false) UUID cityId,
            @RequestParam(required = false) UUID categoryId,
            @RequestParam(required = false) EventFormat format,
            @RequestParam(required = false) Boolean free,
            @RequestParam(required = false) Boolean hasCertificate,
            @RequestParam(required = false) Boolean hasPrizes,
            @RequestParam(required = false) TargetAudience audience,
            @RequestParam(required = false) String keyword,
            @RequestParam(required = false) Instant startDateFrom,
            @RequestParam(required = false) Instant startDateTo,
            @Parameter(description = "Мероприятия, идущие в интервале [activeFrom, activeTo): endAt > activeFrom")
            @RequestParam(required = false) Instant activeFrom,
            @Parameter(description = "Мероприятия, идущие в интервале [activeFrom, activeTo): startAt < activeTo")
            @RequestParam(required = false) Instant activeTo,
            @RequestParam(required = false) Boolean openRegistrationOnly,
            @Parameter(description = "Только мероприятия указанной организации")
            @RequestParam(required = false) UUID organizationId,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size,
            @RequestParam(defaultValue = "startAt,asc") String sort
    ) {
        String[] sortParams = sort.split(",");
        String sortProperty = sortParams[0];
        Sort.Direction sortDirection = sortParams.length > 1 && sortParams[1].equalsIgnoreCase("desc")
                ? Sort.Direction.DESC
                : Sort.Direction.ASC;

        Pageable pageable = PageRequest.of(page, Math.min(size, 100), Sort.by(sortDirection, sortProperty));

        PageResponse<EventSummaryResponse> feed = eventService.getPublicFeed(
                cityId, categoryId, format, free, hasCertificate, hasPrizes, audience,
                keyword, startDateFrom, startDateTo, activeFrom, activeTo, openRegistrationOnly, organizationId, pageable
        );

        return ApiResponse.success(feed);
    }

    @Operation(summary = "Получить детальную информацию о мероприятии по ID")
    @GetMapping("/{id}")
    public ApiResponse<EventResponse> getEventById(@PathVariable UUID id) {
        return ApiResponse.success(eventService.getEventById(id));
    }
}

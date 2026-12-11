package kz.eventhub.event;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import kz.eventhub.common.response.ApiResponse;
import kz.eventhub.event.dto.CreateEventRequest;
import kz.eventhub.event.dto.EventResponse;
import kz.eventhub.event.dto.EventSummaryResponse;
import kz.eventhub.event.dto.UpdateEventRequest;
import kz.eventhub.security.SecurityUtils;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

import lombok.RequiredArgsConstructor;

import java.util.List;
import java.util.UUID;

@Tag(name = "Organizer Events", description = "Кабинет организатора: создание, редактирование и отправка мероприятий на модерацию")
@RestController
@RequestMapping("/api/v1/organizer/events")
@RequiredArgsConstructor
public class OrganizerEventController {

    private final EventService eventService;

    @Operation(summary = "Создать новое мероприятие (сохраняется в DRAFT)")
    @PostMapping
    public ApiResponse<EventResponse> createEvent(@Valid @RequestBody CreateEventRequest request) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success("Мероприятие успешно создано (черновик)",
                eventService.createEvent(currentUserId, request));
    }

    @Operation(summary = "Редактировать собственное мероприятие")
    @PatchMapping("/{id}")
    public ApiResponse<EventResponse> updateEvent(
            @PathVariable UUID id,
            @Valid @RequestBody UpdateEventRequest request
    ) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success("Мероприятие успешно обновлено",
                eventService.updateEvent(currentUserId, id, request));
    }

    @Operation(summary = "Отправить мероприятие на модерацию")
    @PostMapping("/{id}/submit")
    public ApiResponse<EventResponse> submitForModeration(@PathVariable UUID id) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success("Мероприятие отправлено на модерацию",
                eventService.submitForModeration(currentUserId, id));
    }

    @Operation(summary = "Получить список мероприятий: всех моих, либо всех мероприятий организации (organizationId), участником которой я являюсь")
    @GetMapping
    public ApiResponse<List<EventSummaryResponse>> getMyEvents(
            @RequestParam(required = false) UUID organizationId
    ) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        if (organizationId != null) {
            return ApiResponse.success(eventService.getOrganizationEvents(currentUserId, organizationId));
        }
        return ApiResponse.success(eventService.getMyEvents(currentUserId));
    }
}

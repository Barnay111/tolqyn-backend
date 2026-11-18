package kz.eventhub.admin;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import kz.eventhub.admin.dto.RejectEventRequest;
import kz.eventhub.common.response.ApiResponse;
import kz.eventhub.common.response.PageResponse;
import kz.eventhub.event.dto.EventResponse;
import kz.eventhub.event.dto.EventSummaryResponse;
import kz.eventhub.organization.dto.OrganizationResponse;
import kz.eventhub.security.SecurityUtils;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.domain.Sort;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;
import java.util.UUID;

@Tag(name = "Admin / Moderator", description = "Панель администратора и модератора: проверка мероприятий и организаций")
@RestController
@RequestMapping("/api/v1/admin")
public class AdminController {

    private final AdminService adminService;

    public AdminController(AdminService adminService) {
        this.adminService = adminService;
    }

    @Operation(summary = "Получить список мероприятий на модерации")
    @GetMapping("/events/pending")
    public ApiResponse<PageResponse<EventSummaryResponse>> getPendingEvents(
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size
    ) {
        Pageable pageable = PageRequest.of(page, Math.min(size, 100), Sort.by(Sort.Direction.ASC, "createdAt"));
        return ApiResponse.success(adminService.getPendingEvents(pageable));
    }

    @Operation(summary = "Одобрить публикацию мероприятия")
    @PostMapping("/events/{id}/approve")
    public ApiResponse<EventResponse> approveEvent(@PathVariable UUID id) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success("Мероприятие успешно одобрено и опубликовано",
                adminService.approveEvent(currentUserId, id));
    }

    @Operation(summary = "Отклонить публикацию мероприятия с указанием причины")
    @PostMapping("/events/{id}/reject")
    public ApiResponse<EventResponse> rejectEvent(
            @PathVariable UUID id,
            @Valid @RequestBody RejectEventRequest request
    ) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success("Публикация мероприятия отклонена",
                adminService.rejectEvent(currentUserId, id, request.reason()));
    }

    @Operation(summary = "Получить список невертифицированных заявок организаций")
    @GetMapping("/organizations/pending")
    public ApiResponse<List<OrganizationResponse>> getPendingOrganizations() {
        return ApiResponse.success(adminService.getPendingOrganizations());
    }

    @Operation(summary = "Подтвердить или отклонить заявку организации")
    @PatchMapping("/organizations/{id}/verify")
    public ApiResponse<OrganizationResponse> verifyOrganization(
            @PathVariable UUID id,
            @RequestParam boolean approve
    ) {
        return ApiResponse.success(approve ? "Организация верифицирована" : "Заявка организации отклонена",
                adminService.verifyOrganization(id, approve));
    }
}

package kz.eventhub.organization;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import kz.eventhub.common.response.ApiResponse;
import kz.eventhub.organization.dto.CreateOrganizationRequest;
import kz.eventhub.organization.dto.OrganizationProfileResponse;
import kz.eventhub.organization.dto.OrganizationResponse;
import kz.eventhub.security.SecurityUtils;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;
import java.util.UUID;

@Tag(name = "Organizations", description = "Управление организациями и подачи заявок")
@RestController
@RequestMapping("/api/v1/organizations")
public class OrganizationController {

    private final OrganizationService organizationService;

    public OrganizationController(OrganizationService organizationService) {
        this.organizationService = organizationService;
    }

    @Operation(summary = "Подать заявку на создание организации (получение статуса организатора)")
    @PostMapping
    public ApiResponse<OrganizationResponse> createOrganizationRequest(@Valid @RequestBody CreateOrganizationRequest request) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success("Заявка на создание организации отправлена",
                organizationService.createOrganizationRequest(currentUserId, request));
    }

    @Operation(summary = "Публичный профиль подтверждённой организации (описание, контакты)")
    @GetMapping("/{id}")
    public ApiResponse<OrganizationProfileResponse> getOrganizationProfile(@PathVariable UUID id) {
        return ApiResponse.success(organizationService.getPublicProfile(id));
    }

    @Operation(summary = "Получить список моих организаций")
    @GetMapping("/me")
    public ApiResponse<List<OrganizationResponse>> getMyOrganizations() {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success(organizationService.getMyOrganizations(currentUserId));
    }
}

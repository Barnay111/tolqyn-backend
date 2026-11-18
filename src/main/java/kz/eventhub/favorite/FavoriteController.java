package kz.eventhub.favorite;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import kz.eventhub.common.response.ApiResponse;
import kz.eventhub.common.response.PageResponse;
import kz.eventhub.event.dto.EventSummaryResponse;
import kz.eventhub.security.SecurityUtils;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.domain.Sort;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

import java.util.UUID;

@Tag(name = "Favorites", description = "Управление избранными мероприятиями пользователя")
@RestController
@RequestMapping("/api/v1/users/me/favorites")
public class FavoriteController {

    private final FavoriteService favoriteService;

    public FavoriteController(FavoriteService favoriteService) {
        this.favoriteService = favoriteService;
    }

    @Operation(summary = "Получить список избранных мероприятий текущего пользователя")
    @GetMapping
    public ApiResponse<PageResponse<EventSummaryResponse>> getMyFavorites(
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size
    ) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        Pageable pageable = PageRequest.of(page, Math.min(size, 100), Sort.by(Sort.Direction.DESC, "createdAt"));
        return ApiResponse.success(favoriteService.getUserFavorites(currentUserId, pageable));
    }

    @Operation(summary = "Добавить мероприятие в избранное")
    @PostMapping("/{eventId}")
    public ApiResponse<Void> addFavorite(@PathVariable UUID eventId) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        favoriteService.addFavorite(currentUserId, eventId);
        return ApiResponse.success("Мероприятие добавлено в избранное", null);
    }

    @Operation(summary = "Удалить мероприятие из избранного")
    @DeleteMapping("/{eventId}")
    public ApiResponse<Void> removeFavorite(@PathVariable UUID eventId) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        favoriteService.removeFavorite(currentUserId, eventId);
        return ApiResponse.success("Мероприятие удалено из избранного", null);
    }
}

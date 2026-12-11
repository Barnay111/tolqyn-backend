package kz.eventhub.user;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import kz.eventhub.common.response.ApiResponse;
import kz.eventhub.security.SecurityUtils;
import kz.eventhub.user.dto.UpdateProfileRequest;
import kz.eventhub.user.dto.UserProfileResponse;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;

import java.util.UUID;

@Tag(name = "User Profile", description = "Управление профилем текущего пользователя")
@RestController
@RequestMapping("/api/v1/users/me")
public class UserController {

    private final UserService userService;

    public UserController(UserService userService) {
        this.userService = userService;
    }

    @Operation(summary = "Получить профиль текущего пользователя")
    @GetMapping
    public ApiResponse<UserProfileResponse> getMyProfile() {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success(userService.getProfile(currentUserId));
    }

    @Operation(summary = "Обновить профиль текущего пользователя")
    @PatchMapping
    public ApiResponse<UserProfileResponse> updateMyProfile(@Valid @RequestBody UpdateProfileRequest request) {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        return ApiResponse.success("Профиль успешно обновлен", userService.updateProfile(currentUserId, request));
    }

    @Operation(summary = "Удалить аккаунт текущего пользователя",
            description = "Необратимо обезличивает персональные данные, удаляет избранное, сессии и членство в организациях")
    @DeleteMapping
    @ResponseStatus(HttpStatus.OK)
    public ApiResponse<Void> deleteMyAccount() {
        UUID currentUserId = SecurityUtils.getCurrentUserId();
        userService.deleteAccount(currentUserId);
        return ApiResponse.success("Аккаунт удалён", null);
    }
}

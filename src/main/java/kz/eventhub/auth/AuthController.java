package kz.eventhub.auth;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import kz.eventhub.auth.dto.AuthResponse;
import kz.eventhub.auth.dto.LoginRequest;
import kz.eventhub.auth.dto.RefreshTokenRequest;
import kz.eventhub.auth.dto.RegisterRequest;
import kz.eventhub.common.response.ApiResponse;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@Tag(name = "Auth", description = "Регистрация, авторизация и управление токенами")
@RestController
@RequestMapping("/api/v1/auth")
public class AuthController {

    private final AuthService authService;

    public AuthController(AuthService authService) {
        this.authService = authService;
    }

    @Operation(summary = "Регистрация нового пользователя")
    @PostMapping("/register")
    public ApiResponse<AuthResponse> register(@Valid @RequestBody RegisterRequest request) {
        return ApiResponse.success("Пользователь успешно зарегистрирован", authService.register(request));
    }

    @Operation(summary = "Вход в аккаунт")
    @PostMapping("/login")
    public ApiResponse<AuthResponse> login(@Valid @RequestBody LoginRequest request) {
        return ApiResponse.success("Успешная авторизация", authService.login(request));
    }

    @Operation(summary = "Обновление access токена по refresh токену")
    @PostMapping("/refresh")
    public ApiResponse<AuthResponse> refreshToken(@Valid @RequestBody RefreshTokenRequest request) {
        return ApiResponse.success("Токен успешно обновлён", authService.refreshToken(request));
    }

    @Operation(summary = "Выход из аккаунта (отзыв refresh токена)")
    @PostMapping("/logout")
    public ApiResponse<Void> logout(@Valid @RequestBody RefreshTokenRequest request) {
        authService.logout(request.refreshToken());
        return ApiResponse.success("Выход выполнен успешно", null);
    }
}

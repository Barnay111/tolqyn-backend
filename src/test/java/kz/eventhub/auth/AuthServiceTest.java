package kz.eventhub.auth;

import kz.eventhub.auth.dto.AuthResponse;
import kz.eventhub.auth.dto.LoginRequest;
import kz.eventhub.auth.dto.RegisterRequest;
import kz.eventhub.city.CityRepository;
import kz.eventhub.common.exception.DuplicateResourceException;
import kz.eventhub.security.JwtTokenProvider;
import kz.eventhub.security.UserPrincipal;
import kz.eventhub.user.User;
import kz.eventhub.user.UserRepository;
import kz.eventhub.user.UserRole;
import kz.eventhub.user.UserStatus;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.core.Authentication;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.test.util.ReflectionTestUtils;

import java.time.Instant;
import java.util.Optional;
import java.util.Set;
import java.util.UUID;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class AuthServiceTest {

    @Mock
    private UserRepository userRepository;

    @Mock
    private CityRepository cityRepository;

    @Mock
    private RefreshTokenRepository refreshTokenRepository;

    @Mock
    private PasswordEncoder passwordEncoder;

    @Mock
    private AuthenticationManager authenticationManager;

    private JwtTokenProvider tokenProvider;
    private AuthService authService;

    @BeforeEach
    void setUp() {
        tokenProvider = new JwtTokenProvider("404E635266556A586E3272357538782F413F4428472B4B6250645367566B5970", 3600000L);
        authService = new AuthService(
                userRepository,
                cityRepository,
                refreshTokenRepository,
                passwordEncoder,
                authenticationManager,
                tokenProvider
        );
        ReflectionTestUtils.setField(authService, "refreshExpirationMs", 604800000L);
    }

    @Test
    @DisplayName("Успешная регистрация нового пользователя")
    void register_Success() {
        RegisterRequest request = new RegisterRequest("user@example.com", "password123", "Test User", null, "RU");

        when(userRepository.existsByEmail("user@example.com")).thenReturn(false);
        when(passwordEncoder.encode("password123")).thenReturn("encodedPassword");
        when(userRepository.save(any(User.class))).thenAnswer(invocation -> invocation.getArgument(0));

        AuthResponse response = authService.register(request);

        assertNotNull(response);
        assertEquals("user@example.com", response.email());
        assertEquals("Test User", response.fullName());
        assertNotNull(response.accessToken());
        verify(userRepository).save(any(User.class));
    }

    @Test
    @DisplayName("Ошибка регистрации при существующем email")
    void register_DuplicateEmail_ThrowsException() {
        RegisterRequest request = new RegisterRequest("user@example.com", "password123", "Test User", null, "RU");
        when(userRepository.existsByEmail("user@example.com")).thenReturn(true);

        assertThrows(DuplicateResourceException.class, () -> authService.register(request));
    }

    @Test
    @DisplayName("Успешный вход пользователя")
    void login_Success() {
        LoginRequest request = new LoginRequest("user@example.com", "password123");
        User user = User.builder()
                .id(UUID.randomUUID())
                .email("user@example.com")
                .passwordHash("encodedPassword")
                .fullName("Test User")
                .status(UserStatus.ACTIVE)
                .roles(Set.of(UserRole.ROLE_USER))
                .createdAt(Instant.now())
                .updatedAt(Instant.now())
                .build();

        UserPrincipal principal = UserPrincipal.create(user);
        Authentication authenticationToken = new UsernamePasswordAuthenticationToken(principal, "password123", principal.getAuthorities());

        when(authenticationManager.authenticate(any(UsernamePasswordAuthenticationToken.class))).thenReturn(authenticationToken);
        when(userRepository.findById(user.getId())).thenReturn(Optional.of(user));

        AuthResponse response = authService.login(request);

        assertNotNull(response);
        assertNotNull(response.accessToken());
        assertEquals(user.getId(), response.userId());
    }
}

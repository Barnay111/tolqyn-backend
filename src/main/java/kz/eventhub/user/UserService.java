package kz.eventhub.user;

import kz.eventhub.auth.RefreshTokenRepository;
import kz.eventhub.city.City;
import kz.eventhub.city.CityRepository;
import kz.eventhub.common.exception.ResourceNotFoundException;
import kz.eventhub.favorite.FavoriteRepository;
import kz.eventhub.organization.OrganizationMemberRepository;
import kz.eventhub.user.dto.UpdateProfileRequest;
import kz.eventhub.user.dto.UserProfileResponse;
import kz.eventhub.user.mapper.UserMapper;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.Instant;
import java.util.UUID;

@Service
public class UserService {

    private final UserRepository userRepository;
    private final CityRepository cityRepository;
    private final UserMapper userMapper;
    private final RefreshTokenRepository refreshTokenRepository;
    private final FavoriteRepository favoriteRepository;
    private final OrganizationMemberRepository organizationMemberRepository;

    public UserService(UserRepository userRepository,
                       CityRepository cityRepository,
                       UserMapper userMapper,
                       RefreshTokenRepository refreshTokenRepository,
                       FavoriteRepository favoriteRepository,
                       OrganizationMemberRepository organizationMemberRepository) {
        this.userRepository = userRepository;
        this.cityRepository = cityRepository;
        this.userMapper = userMapper;
        this.refreshTokenRepository = refreshTokenRepository;
        this.favoriteRepository = favoriteRepository;
        this.organizationMemberRepository = organizationMemberRepository;
    }

    @Transactional(readOnly = true)
    public UserProfileResponse getProfile(UUID userId) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Пользователь", "id", userId));
        return userMapper.toProfileResponse(user);
    }

    @Transactional
    public UserProfileResponse updateProfile(UUID userId, UpdateProfileRequest request) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Пользователь", "id", userId));

        if (request.fullName() != null && !request.fullName().isBlank()) {
            user.setFullName(request.fullName().trim());
        }

        if (request.cityId() != null) {
            City city = cityRepository.findById(request.cityId())
                    .orElseThrow(() -> new ResourceNotFoundException("Город", "id", request.cityId()));
            user.setCity(city);
        }

        if (request.preferredLanguage() != null && !request.preferredLanguage().isBlank()) {
            user.setPreferredLanguage(request.preferredLanguage());
        }

        user.setUpdatedAt(Instant.now());
        User updated = userRepository.save(user);

        return userMapper.toProfileResponse(updated);
    }

    /**
     * Удаление аккаунта по запросу пользователя (требование App Store 5.1.1(v) и Google Play).
     * <p>
     * Строку в {@code users} физически не удаляем: на неё ссылаются опубликованные мероприятия,
     * организации и история модерации. Вместо этого персональные данные обезличиваются,
     * а сессии, избранное и членство в организациях удаляются. Email освобождается —
     * с ним можно зарегистрироваться заново.
     */
    @Transactional
    public void deleteAccount(UUID userId) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Пользователь", "id", userId));

        refreshTokenRepository.deleteByUserId(userId);
        favoriteRepository.deleteByUserId(userId);
        organizationMemberRepository.deleteByUserId(userId);

        user.setEmail("deleted-" + userId + "@deleted.invalid");
        user.setFullName("Удалённый пользователь");
        // не BCrypt-хеш: ни один пароль с ним не совпадёт
        user.setPasswordHash("!deleted");
        user.setCity(null);
        user.getRoles().clear();
        user.setStatus(UserStatus.DELETED);
        user.setUpdatedAt(Instant.now());
        userRepository.save(user);
    }
}

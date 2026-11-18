package kz.eventhub.user;

import kz.eventhub.city.City;
import kz.eventhub.city.CityRepository;
import kz.eventhub.common.exception.ResourceNotFoundException;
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

    public UserService(UserRepository userRepository, CityRepository cityRepository, UserMapper userMapper) {
        this.userRepository = userRepository;
        this.cityRepository = cityRepository;
        this.userMapper = userMapper;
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
}

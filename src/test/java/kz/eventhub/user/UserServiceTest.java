package kz.eventhub.user;

import kz.eventhub.auth.RefreshTokenRepository;
import kz.eventhub.city.City;
import kz.eventhub.city.CityRepository;
import kz.eventhub.favorite.FavoriteRepository;
import kz.eventhub.organization.OrganizationMemberRepository;
import kz.eventhub.user.mapper.UserMapper;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.util.HashSet;
import java.util.Optional;
import java.util.Set;
import java.util.UUID;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class UserServiceTest {

    @Mock private UserRepository userRepository;
    @Mock private CityRepository cityRepository;
    @Mock private UserMapper userMapper;
    @Mock private RefreshTokenRepository refreshTokenRepository;
    @Mock private FavoriteRepository favoriteRepository;
    @Mock private OrganizationMemberRepository organizationMemberRepository;

    @InjectMocks private UserService userService;

    @Test
    @DisplayName("deleteAccount: обезличивает данные и удаляет связанные записи")
    void deleteAccount_anonymizesUserAndRemovesPersonalRecords() {
        UUID id = UUID.randomUUID();
        User user = new User();
        user.setId(id);
        user.setEmail("alua@example.kz");
        user.setFullName("Алуа");
        user.setPasswordHash("$2a$10$hash");
        user.setCity(new City());
        user.setRoles(new HashSet<>(Set.of(UserRole.USER, UserRole.ORGANIZER)));
        user.setStatus(UserStatus.ACTIVE);
        when(userRepository.findById(id)).thenReturn(Optional.of(user));

        userService.deleteAccount(id);

        verify(refreshTokenRepository).deleteByUserId(id);
        verify(favoriteRepository).deleteByUserId(id);
        verify(organizationMemberRepository).deleteByUserId(id);
        verify(userRepository).save(user);
        assertThat(user.getEmail()).isEqualTo("deleted-" + id + "@deleted.invalid");
        assertThat(user.getFullName()).doesNotContain("Алуа");
        assertThat(user.getPasswordHash()).doesNotStartWith("$2");
        assertThat(user.getCity()).isNull();
        assertThat(user.getRoles()).isEmpty();
        assertThat(user.getStatus()).isEqualTo(UserStatus.DELETED);
    }
}

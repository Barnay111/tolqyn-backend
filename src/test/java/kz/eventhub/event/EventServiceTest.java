package kz.eventhub.event;

import kz.eventhub.category.CategoryRepository;
import kz.eventhub.city.City;
import kz.eventhub.city.CityRepository;
import kz.eventhub.common.exception.BadRequestException;
import kz.eventhub.common.exception.ResourceNotFoundException;
import kz.eventhub.event.dto.CreateEventRequest;
import kz.eventhub.event.dto.EventResponse;
import kz.eventhub.event.mapper.EventMapper;
import kz.eventhub.organization.OrganizationMemberRepository;
import kz.eventhub.organization.OrganizationRepository;
import kz.eventhub.tag.TagRepository;
import kz.eventhub.user.User;
import kz.eventhub.user.UserRepository;
import kz.eventhub.user.UserRole;
import kz.eventhub.user.UserStatus;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.math.BigDecimal;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.List;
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
class EventServiceTest {

    @Mock
    private EventRepository eventRepository;

    @Mock
    private CityRepository cityRepository;

    @Mock
    private CategoryRepository categoryRepository;

    @Mock
    private TagRepository tagRepository;

    @Mock
    private OrganizationRepository organizationRepository;

    @Mock
    private OrganizationMemberRepository organizationMemberRepository;

    @Mock
    private UserRepository userRepository;

    @Mock
    private EventMapper eventMapper;

    @InjectMocks
    private EventService eventService;

    @Test
    @DisplayName("Успешное создание мероприятия в черновике")
    void createEvent_Success() {
        UUID userId = UUID.randomUUID();
        UUID cityId = UUID.randomUUID();
        Instant now = Instant.now();
        Instant startAt = now.plus(1, ChronoUnit.DAYS);
        Instant endAt = now.plus(2, ChronoUnit.DAYS);

        CreateEventRequest request = new CreateEventRequest(
                "Kyzylorda Hackathon 2026",
                "Хакатон для разработчиков",
                startAt,
                endAt,
                null,
                cityId,
                null,
                "IT Hub",
                EventFormat.OFFLINE,
                BigDecimal.ZERO,
                "KZT",
                true,
                true,
                true,
                "https://hackathon.kz",
                Set.of(),
                Set.of(),
                Set.of(TargetAudience.STUDENT)
        );

        User user = User.builder().id(userId).email("organizer@hub.kz").status(UserStatus.ACTIVE).roles(Set.of(UserRole.ROLE_ORGANIZER)).build();
        City city = City.builder().id(cityId).name("Кызылорда").code("kyzylorda").build();

        when(userRepository.findById(userId)).thenReturn(Optional.of(user));
        when(cityRepository.findById(cityId)).thenReturn(Optional.of(city));
        when(eventRepository.save(any(Event.class))).thenAnswer(i -> i.getArgument(0));

        EventResponse expectedResponse = new EventResponse(
                UUID.randomUUID(), "Kyzylorda Hackathon 2026", "Хакатон для разработчиков",
                startAt, endAt, null, null, null, "IT Hub", EventFormat.OFFLINE,
                BigDecimal.ZERO, "KZT", true, true, true, PublicationStatus.DRAFT, EventStatus.SCHEDULED,
                "https://hackathon.kz", null, List.of(), List.of(), Set.of(TargetAudience.STUDENT), userId, now, null
        );

        when(eventMapper.toResponse(any(Event.class))).thenReturn(expectedResponse);

        EventResponse response = eventService.createEvent(userId, request);

        assertNotNull(response);
        assertEquals("Kyzylorda Hackathon 2026", response.title());
        assertEquals(PublicationStatus.DRAFT, response.publicationStatus());
        verify(eventRepository).save(any(Event.class));
    }

    @Test
    @DisplayName("Ошибка создания мероприятия если дата начала позже даты окончания")
    void createEvent_InvalidDates_ThrowsException() {
        UUID userId = UUID.randomUUID();
        UUID cityId = UUID.randomUUID();
        Instant now = Instant.now();
        Instant startAt = now.plus(2, ChronoUnit.DAYS);
        Instant endAt = now.plus(1, ChronoUnit.DAYS); // Invalid: startAt > endAt

        CreateEventRequest request = new CreateEventRequest(
                "Test Event", "Desc", startAt, endAt, null, cityId, null,
                null, EventFormat.ONLINE, BigDecimal.ZERO, "KZT", true, false, false,
                null, Set.of(), Set.of(), Set.of()
        );

        assertThrows(BadRequestException.class, () -> eventService.createEvent(userId, request));
    }
}

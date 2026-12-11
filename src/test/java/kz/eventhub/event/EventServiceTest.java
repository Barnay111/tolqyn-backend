package kz.eventhub.event;

import kz.eventhub.category.CategoryRepository;
import kz.eventhub.city.City;
import kz.eventhub.city.CityRepository;
import kz.eventhub.common.exception.BadRequestException;
import kz.eventhub.common.exception.ForbiddenException;
import kz.eventhub.common.exception.ResourceNotFoundException;
import kz.eventhub.event.dto.CreateEventRequest;
import kz.eventhub.event.dto.EventResponse;
import kz.eventhub.event.dto.PerformerDto;
import kz.eventhub.event.dto.EventSummaryResponse;
import kz.eventhub.event.mapper.EventMapper;
import kz.eventhub.organization.Organization;
import kz.eventhub.organization.OrganizationMemberRepository;
import kz.eventhub.organization.OrganizationRepository;
import kz.eventhub.organization.VerificationStatus;
import kz.eventhub.tag.TagRepository;
import kz.eventhub.user.User;
import kz.eventhub.user.UserRepository;
import kz.eventhub.user.UserRole;
import kz.eventhub.user.UserStatus;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.data.domain.Sort;
import org.springframework.data.jpa.domain.Specification;

import java.math.BigDecimal;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.List;
import java.util.Optional;
import java.util.Set;
import java.util.UUID;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyList;
import static org.mockito.Mockito.never;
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
                Set.of(TargetAudience.STUDENT),
                List.of(new PerformerDto("  Кайрат Нуртас ", "Певец", "  ", null))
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
                "https://hackathon.kz", null, List.of(), List.of(), Set.of(TargetAudience.STUDENT), List.of(), userId, now, null
        );

        when(eventMapper.toResponse(any(Event.class))).thenReturn(expectedResponse);

        EventResponse response = eventService.createEvent(userId, request);

        assertNotNull(response);
        assertEquals("Kyzylorda Hackathon 2026", response.title());
        assertEquals(PublicationStatus.DRAFT, response.publicationStatus());

        ArgumentCaptor<Event> saved = ArgumentCaptor.forClass(Event.class);
        verify(eventRepository).save(saved.capture());
        assertEquals(1, saved.getValue().getPerformers().size());
        Performer performer = saved.getValue().getPerformers().get(0);
        assertEquals("Кайрат Нуртас", performer.getName());
        assertEquals("Певец", performer.getRole());
        assertNull(performer.getDescription()); // blank → null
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
                null, Set.of(), Set.of(), Set.of(), null
        );

        assertThrows(BadRequestException.class, () -> eventService.createEvent(userId, request));
    }

    @Test
    @DisplayName("Нельзя создать мероприятие от имени неверифицированной организации")
    void createEvent_UnverifiedOrganization_ThrowsForbidden() {
        UUID userId = UUID.randomUUID();
        UUID cityId = UUID.randomUUID();
        UUID orgId = UUID.randomUUID();
        Instant now = Instant.now();

        CreateEventRequest request = new CreateEventRequest(
                "Test Event", "Desc", now.plus(1, ChronoUnit.DAYS), now.plus(2, ChronoUnit.DAYS), null, cityId, orgId,
                null, EventFormat.ONLINE, BigDecimal.ZERO, "KZT", true, false, false,
                null, Set.of(), Set.of(), Set.of(), null
        );

        User user = User.builder().id(userId).email("organizer@hub.kz").status(UserStatus.ACTIVE).roles(Set.of(UserRole.ROLE_ORGANIZER)).build();
        City city = City.builder().id(cityId).name("Кызылорда").code("kyzylorda").build();
        Organization pendingOrg = Organization.builder().id(orgId).name("Pending Org").verificationStatus(VerificationStatus.PENDING).build();

        when(userRepository.findById(userId)).thenReturn(Optional.of(user));
        when(cityRepository.findById(cityId)).thenReturn(Optional.of(city));
        when(organizationRepository.findById(orgId)).thenReturn(Optional.of(pendingOrg));
        when(organizationMemberRepository.existsByOrganizationIdAndUserId(orgId, userId)).thenReturn(true);

        assertThrows(ForbiddenException.class, () -> eventService.createEvent(userId, request));
        verify(eventRepository, never()).save(any(Event.class));
    }

    @Test
    @DisplayName("Список мероприятий организации доступен её участнику")
    @SuppressWarnings("unchecked")
    void getOrganizationEvents_Member_ReturnsEvents() {
        UUID userId = UUID.randomUUID();
        UUID orgId = UUID.randomUUID();
        List<EventSummaryResponse> expected = List.of();

        when(organizationRepository.existsById(orgId)).thenReturn(true);
        when(organizationMemberRepository.existsByOrganizationIdAndUserId(orgId, userId)).thenReturn(true);
        when(eventRepository.findAll(any(Specification.class), any(Sort.class))).thenReturn(List.of());
        when(eventMapper.toSummaryResponseList(anyList())).thenReturn(expected);

        assertEquals(expected, eventService.getOrganizationEvents(userId, orgId));
    }

    @Test
    @DisplayName("Список мероприятий организации недоступен не-участнику")
    @SuppressWarnings("unchecked")
    void getOrganizationEvents_NotMember_ThrowsForbidden() {
        UUID userId = UUID.randomUUID();
        UUID orgId = UUID.randomUUID();

        when(organizationRepository.existsById(orgId)).thenReturn(true);
        when(organizationMemberRepository.existsByOrganizationIdAndUserId(orgId, userId)).thenReturn(false);

        assertThrows(ForbiddenException.class, () -> eventService.getOrganizationEvents(userId, orgId));
        verify(eventRepository, never()).findAll(any(Specification.class), any(Sort.class));
    }
}

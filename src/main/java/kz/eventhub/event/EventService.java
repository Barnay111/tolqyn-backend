package kz.eventhub.event;

import kz.eventhub.category.Category;
import kz.eventhub.category.CategoryRepository;
import kz.eventhub.city.City;
import kz.eventhub.city.CityRepository;
import kz.eventhub.common.exception.BadRequestException;
import kz.eventhub.common.exception.ForbiddenException;
import kz.eventhub.common.exception.ResourceNotFoundException;
import kz.eventhub.common.response.PageResponse;
import kz.eventhub.event.dto.CreateEventRequest;
import kz.eventhub.event.dto.EventResponse;
import kz.eventhub.event.dto.EventSummaryResponse;
import kz.eventhub.event.dto.PerformerDto;
import kz.eventhub.event.dto.UpdateEventRequest;
import kz.eventhub.event.mapper.EventMapper;
import kz.eventhub.organization.Organization;
import kz.eventhub.organization.OrganizationMemberRepository;
import kz.eventhub.organization.OrganizationRepository;
import kz.eventhub.organization.VerificationStatus;
import kz.eventhub.security.SecurityUtils;
import kz.eventhub.tag.Tag;
import kz.eventhub.tag.TagRepository;
import kz.eventhub.user.User;
import kz.eventhub.user.UserRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.cache.annotation.CacheEvict;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.domain.Sort;
import org.springframework.data.jpa.domain.Specification;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.UUID;

@Slf4j
@Service
@RequiredArgsConstructor
public class EventService {

    private final EventRepository eventRepository;
    private final CityRepository cityRepository;
    private final CategoryRepository categoryRepository;
    private final TagRepository tagRepository;
    private final OrganizationRepository organizationRepository;
    private final OrganizationMemberRepository organizationMemberRepository;
    private final UserRepository userRepository;
    private final EventMapper eventMapper;

    @Transactional(readOnly = true)
    public PageResponse<EventSummaryResponse> getPublicFeed(
            UUID cityId,
            UUID categoryId,
            EventFormat format,
            Boolean freeOnly,
            Boolean hasCertificate,
            Boolean hasPrizes,
            TargetAudience audience,
            String keyword,
            Instant startDateFrom,
            Instant startDateTo,
            Instant activeFrom,
            Instant activeTo,
            Boolean openRegistrationOnly,
            UUID organizationId,
            Pageable pageable
    ) {
        Specification<Event> spec = EventSpecification.filterEvents(
                PublicationStatus.PUBLISHED,
                cityId,
                categoryId,
                format,
                freeOnly,
                hasCertificate,
                hasPrizes,
                audience,
                keyword,
                startDateFrom,
                startDateTo,
                activeFrom,
                activeTo,
                openRegistrationOnly,
                organizationId
        );

        Page<Event> eventsPage = eventRepository.findAll(spec, pageable);
        Page<EventSummaryResponse> dtoPage = eventsPage.map(eventMapper::toSummaryResponse);
        return PageResponse.from(dtoPage);
    }

    @Transactional(readOnly = true)
    public EventResponse getEventById(UUID id) {
        Event event = eventRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Мероприятие", "id", id));

        if (event.getPublicationStatus() != PublicationStatus.PUBLISHED) {
            boolean isAdminOrMod = SecurityUtils.hasRole("ROLE_ADMIN") || SecurityUtils.hasRole("ROLE_MODERATOR");
            boolean isOwner = SecurityUtils.getCurrentUser() != null &&
                    event.getCreatedBy().getId().equals(SecurityUtils.getCurrentUserId());

            if (!isAdminOrMod && !isOwner) {
                throw new ForbiddenException("У вас нет прав для просмотра неопубликованного мероприятия");
            }
        }

        return eventMapper.toResponse(event);
    }

    @Transactional
    @CacheEvict(value = "events", allEntries = true)
    public EventResponse createEvent(UUID currentUserId, CreateEventRequest request) {
        validateDates(request.startAt(), request.endAt(), request.registrationDeadline());

        User user = userRepository.findById(currentUserId)
                .orElseThrow(() -> new ResourceNotFoundException("Пользователь", "id", currentUserId));

        City city = cityRepository.findById(request.cityId())
                .orElseThrow(() -> new ResourceNotFoundException("Город", "id", request.cityId()));

        Organization organization = null;
        if (request.organizationId() != null) {
            organization = organizationRepository.findById(request.organizationId())
                    .orElseThrow(() -> new ResourceNotFoundException("Организация", "id", request.organizationId()));

            boolean isMember = organizationMemberRepository.existsByOrganizationIdAndUserId(organization.getId(), currentUserId);
            boolean isAdmin = SecurityUtils.hasRole("ROLE_ADMIN");
            if (!isMember && !isAdmin) {
                throw new ForbiddenException("Вы не являетесь участником указанной организации");
            }
            if (organization.getVerificationStatus() != VerificationStatus.VERIFIED && !isAdmin) {
                throw new ForbiddenException("Организация ещё не прошла верификацию — публиковать мероприятия от её имени нельзя");
            }
        }

        Set<Category> categories = fetchCategories(request.categoryIds());
        Set<Tag> tags = fetchTags(request.tagIds());

        boolean isFree = Boolean.TRUE.equals(request.isFree()) || request.price() == null || request.price().compareTo(BigDecimal.ZERO) <= 0;
        BigDecimal price = isFree ? BigDecimal.ZERO : request.price();

        Instant now = Instant.now();
        Event event = Event.builder()
                .id(UUID.randomUUID())
                .title(request.title().trim())
                .description(request.description().trim())
                .startAt(request.startAt())
                .endAt(request.endAt())
                .registrationDeadline(request.registrationDeadline())
                .city(city)
                .organization(organization)
                .location(request.location() != null ? request.location().trim() : null)
                .format(request.format() != null ? request.format() : EventFormat.OFFLINE)
                .price(price)
                .currency(request.currency() != null ? request.currency() : "KZT")
                .isFree(isFree)
                .hasCertificate(Boolean.TRUE.equals(request.hasCertificate()))
                .hasPrizes(Boolean.TRUE.equals(request.hasPrizes()))
                .publicationStatus(PublicationStatus.DRAFT)
                .eventStatus(EventStatus.SCHEDULED)
                .sourceUrl(request.sourceUrl() != null ? request.sourceUrl().trim() : null)
                .createdBy(user)
                .categories(categories)
                .tags(tags)
                .targetAudiences(request.targetAudiences() != null ? request.targetAudiences() : new HashSet<>())
                .performers(toPerformers(request.performers()))
                .createdAt(now)
                .updatedAt(now)
                .build();

        Event saved = eventRepository.save(event);
        log.info("Created event in DRAFT status: id={}, title={}, createdBy={}", saved.getId(), saved.getTitle(), currentUserId);

        return eventMapper.toResponse(saved);
    }

    @Transactional
    @CacheEvict(value = "events", allEntries = true)
    public EventResponse updateEvent(UUID currentUserId, UUID eventId, UpdateEventRequest request) {
        Event event = eventRepository.findById(eventId)
                .orElseThrow(() -> new ResourceNotFoundException("Мероприятие", "id", eventId));

        checkOwnership(currentUserId, event);

        Instant startAt = request.startAt() != null ? request.startAt() : event.getStartAt();
        Instant endAt = request.endAt() != null ? request.endAt() : event.getEndAt();
        Instant deadline = request.registrationDeadline() != null ? request.registrationDeadline() : event.getRegistrationDeadline();

        validateDates(startAt, endAt, deadline);

        eventMapper.updateEventFromDto(request, event);

        if (request.cityId() != null) {
            City city = cityRepository.findById(request.cityId())
                    .orElseThrow(() -> new ResourceNotFoundException("Город", "id", request.cityId()));
            event.setCity(city);
        }

        if (request.isFree() != null || request.price() != null) {
            boolean isFree = Boolean.TRUE.equals(request.isFree()) || (request.price() != null && request.price().compareTo(BigDecimal.ZERO) <= 0);
            event.setFree(isFree);
            event.setPrice(isFree ? BigDecimal.ZERO : (request.price() != null ? request.price() : event.getPrice()));
        }

        if (request.categoryIds() != null) {
            event.setCategories(fetchCategories(request.categoryIds()));
        }

        if (request.tagIds() != null) {
            event.setTags(fetchTags(request.tagIds()));
        }

        if (request.targetAudiences() != null) {
            event.setTargetAudiences(request.targetAudiences());
        }

        if (request.performers() != null) {
            // mutate the managed collection in place so Hibernate rewrites event_performers rows
            event.getPerformers().clear();
            event.getPerformers().addAll(toPerformers(request.performers()));
        }

        event.setUpdatedAt(Instant.now());
        Event updated = eventRepository.save(event);

        log.info("Updated event: id={}, title={}", eventId, updated.getTitle());
        return eventMapper.toResponse(updated);
    }

    @Transactional
    @CacheEvict(value = "events", allEntries = true)
    public EventResponse submitForModeration(UUID currentUserId, UUID eventId) {
        Event event = eventRepository.findById(eventId)
                .orElseThrow(() -> new ResourceNotFoundException("Мероприятие", "id", eventId));

        checkOwnership(currentUserId, event);

        if (event.getPublicationStatus() != PublicationStatus.DRAFT && event.getPublicationStatus() != PublicationStatus.REJECTED) {
            throw new BadRequestException("Мероприятие можно отправить на модерацию только из статуса Черновик или Отклонено");
        }

        event.setPublicationStatus(PublicationStatus.PENDING_REVIEW);
        event.setUpdatedAt(Instant.now());
        Event updated = eventRepository.save(event);

        log.info("Event submitted for moderation: id={}", eventId);
        return eventMapper.toResponse(updated);
    }

    @Transactional(readOnly = true)
    public List<EventSummaryResponse> getMyEvents(UUID currentUserId) {
        Specification<Event> spec = (root, query, cb) -> cb.equal(root.get("createdBy").get("id"), currentUserId);
        List<Event> events = eventRepository.findAll(spec);
        return eventMapper.toSummaryResponseList(events);
    }

    @Transactional(readOnly = true)
    public List<EventSummaryResponse> getOrganizationEvents(UUID currentUserId, UUID organizationId) {
        if (!organizationRepository.existsById(organizationId)) {
            throw new ResourceNotFoundException("Организация", "id", organizationId);
        }

        boolean isMember = organizationMemberRepository.existsByOrganizationIdAndUserId(organizationId, currentUserId);
        if (!isMember && !SecurityUtils.hasRole("ROLE_ADMIN")) {
            throw new ForbiddenException("Вы не являетесь участником указанной организации");
        }

        Specification<Event> spec = (root, query, cb) -> cb.equal(root.get("organization").get("id"), organizationId);
        List<Event> events = eventRepository.findAll(spec, Sort.by(Sort.Direction.DESC, "startAt"));
        return eventMapper.toSummaryResponseList(events);
    }

    private void checkOwnership(UUID userId, Event event) {
        if (SecurityUtils.hasRole("ROLE_ADMIN")) {
            return;
        }

        boolean isCreator = event.getCreatedBy().getId().equals(userId);
        boolean isOrgMember = event.getOrganization() != null &&
                organizationMemberRepository.existsByOrganizationIdAndUserId(event.getOrganization().getId(), userId);

        if (!isCreator && !isOrgMember) {
            throw new ForbiddenException("У вас нет прав на редактирование этого мероприятия");
        }
    }

    private void validateDates(Instant startAt, Instant endAt, Instant deadline) {
        if (startAt.isAfter(endAt)) {
            throw new BadRequestException("Дата начала не может быть позже даты окончания");
        }
        if (deadline != null && deadline.isAfter(startAt)) {
            throw new BadRequestException("Крайний срок регистрации не может быть позже даты начала мероприятия");
        }
    }

    private Set<Category> fetchCategories(Set<UUID> categoryIds) {
        if (categoryIds == null || categoryIds.isEmpty()) {
            return new HashSet<>();
        }
        List<Category> categories = categoryRepository.findAllById(categoryIds);
        return new HashSet<>(categories);
    }

    private List<Performer> toPerformers(List<PerformerDto> performers) {
        if (performers == null) {
            return new ArrayList<>();
        }
        List<Performer> result = new ArrayList<>(performers.size());
        for (PerformerDto dto : performers) {
            result.add(new Performer(
                    dto.name().trim(),
                    blankToNull(dto.role()),
                    blankToNull(dto.description()),
                    blankToNull(dto.imageUrl())
            ));
        }
        return result;
    }

    private static String blankToNull(String value) {
        return value == null || value.isBlank() ? null : value.trim();
    }

    private Set<Tag> fetchTags(Set<UUID> tagIds) {
        if (tagIds == null || tagIds.isEmpty()) {
            return new HashSet<>();
        }
        List<Tag> tags = tagRepository.findAllById(tagIds);
        return new HashSet<>(tags);
    }
}

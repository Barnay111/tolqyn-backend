package kz.eventhub.admin;

import kz.eventhub.common.exception.BadRequestException;
import kz.eventhub.common.exception.ResourceNotFoundException;
import kz.eventhub.common.response.PageResponse;
import kz.eventhub.event.Event;
import kz.eventhub.event.EventRepository;
import kz.eventhub.event.PublicationStatus;
import kz.eventhub.event.dto.EventResponse;
import kz.eventhub.event.dto.EventSummaryResponse;
import kz.eventhub.event.mapper.EventMapper;
import kz.eventhub.organization.OrganizationService;
import kz.eventhub.organization.dto.OrganizationResponse;
import kz.eventhub.user.User;
import kz.eventhub.user.UserRepository;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.cache.annotation.CacheEvict;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.Instant;
import java.util.List;
import java.util.UUID;

@Service
public class AdminService {

    private static final Logger log = LoggerFactory.getLogger(AdminService.class);

    private final EventRepository eventRepository;
    private final ModerationHistoryRepository moderationHistoryRepository;
    private final UserRepository userRepository;
    private final OrganizationService organizationService;
    private final EventMapper eventMapper;

    public AdminService(
            EventRepository eventRepository,
            ModerationHistoryRepository moderationHistoryRepository,
            UserRepository userRepository,
            OrganizationService organizationService,
            EventMapper eventMapper
    ) {
        this.eventRepository = eventRepository;
        this.moderationHistoryRepository = moderationHistoryRepository;
        this.userRepository = userRepository;
        this.organizationService = organizationService;
        this.eventMapper = eventMapper;
    }

    @Transactional(readOnly = true)
    public PageResponse<EventSummaryResponse> getPendingEvents(Pageable pageable) {
        Page<Event> pendingPage = eventRepository.findByPublicationStatus(PublicationStatus.PENDING_REVIEW, pageable);
        Page<EventSummaryResponse> dtoPage = pendingPage.map(eventMapper::toSummaryResponse);
        return PageResponse.from(dtoPage);
    }

    @Transactional
    @CacheEvict(value = "events", allEntries = true)
    public EventResponse approveEvent(UUID moderatorId, UUID eventId) {
        Event event = eventRepository.findById(eventId)
                .orElseThrow(() -> new ResourceNotFoundException("Мероприятие", "id", eventId));

        if (event.getPublicationStatus() != PublicationStatus.PENDING_REVIEW) {
            throw new BadRequestException("Мероприятие не находится на модерации");
        }

        User moderator = userRepository.findById(moderatorId)
                .orElseThrow(() -> new ResourceNotFoundException("Модератор", "id", moderatorId));

        Instant now = Instant.now();
        event.setPublicationStatus(PublicationStatus.PUBLISHED);
        event.setPublishedAt(now);
        event.setUpdatedAt(now);
        event.setRejectionReason(null);

        Event saved = eventRepository.save(event);

        ModerationHistory history = ModerationHistory.builder()
                .id(UUID.randomUUID())
                .event(saved)
                .moderator(moderator)
                .action("APPROVE")
                .createdAt(now)
                .build();
        moderationHistoryRepository.save(history);

        log.info("Event approved: eventId={}, moderatorId={}", eventId, moderatorId);
        return eventMapper.toResponse(saved);
    }

    @Transactional
    @CacheEvict(value = "events", allEntries = true)
    public EventResponse rejectEvent(UUID moderatorId, UUID eventId, String reason) {
        Event event = eventRepository.findById(eventId)
                .orElseThrow(() -> new ResourceNotFoundException("Мероприятие", "id", eventId));

        if (event.getPublicationStatus() != PublicationStatus.PENDING_REVIEW) {
            throw new BadRequestException("Мероприятие не находится на модерации");
        }

        User moderator = userRepository.findById(moderatorId)
                .orElseThrow(() -> new ResourceNotFoundException("Модератор", "id", moderatorId));

        Instant now = Instant.now();
        event.setPublicationStatus(PublicationStatus.REJECTED);
        event.setRejectionReason(reason);
        event.setUpdatedAt(now);

        Event saved = eventRepository.save(event);

        ModerationHistory history = ModerationHistory.builder()
                .id(UUID.randomUUID())
                .event(saved)
                .moderator(moderator)
                .action("REJECT")
                .reason(reason)
                .createdAt(now)
                .build();
        moderationHistoryRepository.save(history);

        log.info("Event rejected: eventId={}, moderatorId={}, reason={}", eventId, moderatorId, reason);
        return eventMapper.toResponse(saved);
    }

    @Transactional(readOnly = true)
    public List<OrganizationResponse> getPendingOrganizations() {
        return organizationService.getPendingOrganizations();
    }

    @Transactional
    public OrganizationResponse verifyOrganization(UUID organizationId, boolean approve) {
        return organizationService.verifyOrganization(organizationId, approve);
    }
}

package kz.eventhub.favorite;

import kz.eventhub.common.exception.DuplicateResourceException;
import kz.eventhub.common.exception.ResourceNotFoundException;
import kz.eventhub.common.response.PageResponse;
import kz.eventhub.event.Event;
import kz.eventhub.event.EventRepository;
import kz.eventhub.event.PublicationStatus;
import kz.eventhub.event.dto.EventSummaryResponse;
import kz.eventhub.event.mapper.EventMapper;
import kz.eventhub.user.User;
import kz.eventhub.user.UserRepository;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.Instant;
import java.util.UUID;

@Service
public class FavoriteService {

    private static final Logger log = LoggerFactory.getLogger(FavoriteService.class);

    private final FavoriteRepository favoriteRepository;
    private final EventRepository eventRepository;
    private final UserRepository userRepository;
    private final EventMapper eventMapper;

    public FavoriteService(
            FavoriteRepository favoriteRepository,
            EventRepository eventRepository,
            UserRepository userRepository,
            EventMapper eventMapper
    ) {
        this.favoriteRepository = favoriteRepository;
        this.eventRepository = eventRepository;
        this.userRepository = userRepository;
        this.eventMapper = eventMapper;
    }

    @Transactional
    public void addFavorite(UUID userId, UUID eventId) {
        if (favoriteRepository.existsByUserIdAndEventId(userId, eventId)) {
            throw new DuplicateResourceException("Мероприятие уже добавлено в избранное");
        }

        Event event = eventRepository.findById(eventId)
                .orElseThrow(() -> new ResourceNotFoundException("Мероприятие", "id", eventId));

        if (event.getPublicationStatus() != PublicationStatus.PUBLISHED) {
            throw new ResourceNotFoundException("Мероприятие недоступно для добавления в избранное");
        }

        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Пользователь", "id", userId));

        Favorite favorite = Favorite.builder()
                .id(UUID.randomUUID())
                .user(user)
                .event(event)
                .createdAt(Instant.now())
                .build();

        favoriteRepository.save(favorite);
        log.info("Added event to favorites: userId={}, eventId={}", userId, eventId);
    }

    @Transactional
    public void removeFavorite(UUID userId, UUID eventId) {
        Favorite favorite = favoriteRepository.findByUserIdAndEventId(userId, eventId)
                .orElseThrow(() -> new ResourceNotFoundException("Мероприятие не найдено в избранном"));

        favoriteRepository.delete(favorite);
        log.info("Removed event from favorites: userId={}, eventId={}", userId, eventId);
    }

    @Transactional(readOnly = true)
    public PageResponse<EventSummaryResponse> getUserFavorites(UUID userId, Pageable pageable) {
        Page<Favorite> favoritesPage = favoriteRepository.findByUserIdAndEventPublicationStatus(
                userId, PublicationStatus.PUBLISHED, pageable
        );

        Page<EventSummaryResponse> dtoPage = favoritesPage.map(f -> eventMapper.toSummaryResponse(f.getEvent()));
        return PageResponse.from(dtoPage);
    }
}

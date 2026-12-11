package kz.eventhub.favorite;

import kz.eventhub.event.PublicationStatus;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.Optional;
import java.util.UUID;

@Repository
public interface FavoriteRepository extends JpaRepository<Favorite, UUID> {

    boolean existsByUserIdAndEventId(UUID userId, UUID eventId);

    void deleteByUserId(UUID userId);

    Optional<Favorite> findByUserIdAndEventId(UUID userId, UUID eventId);

    @Query("SELECT f FROM Favorite f WHERE f.user.id = :userId AND f.event.publicationStatus = :status")
    Page<Favorite> findByUserIdAndEventPublicationStatus(
            @Param("userId") UUID userId,
            @Param("status") PublicationStatus status,
            Pageable pageable
    );
}

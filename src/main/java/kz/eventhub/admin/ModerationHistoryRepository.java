package kz.eventhub.admin;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.UUID;

@Repository
public interface ModerationHistoryRepository extends JpaRepository<ModerationHistory, UUID> {

    List<ModerationHistory> findByEventIdOrderByCreatedAtDesc(UUID eventId);
}

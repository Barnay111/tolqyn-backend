package kz.eventhub.event;

import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.JpaSpecificationExecutor;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.UUID;

@Repository
public interface EventRepository extends JpaRepository<Event, UUID>, JpaSpecificationExecutor<Event> {

    List<Event> findByOrganizationId(UUID organizationId);

    Page<Event> findByPublicationStatus(PublicationStatus status, Pageable pageable);

    long countByOrganizationIdAndPublicationStatus(UUID organizationId, PublicationStatus status);
}

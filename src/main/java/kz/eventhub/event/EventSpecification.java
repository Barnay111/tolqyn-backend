package kz.eventhub.event;

import jakarta.persistence.criteria.Join;
import jakarta.persistence.criteria.JoinType;
import jakarta.persistence.criteria.Predicate;
import kz.eventhub.category.Category;
import org.springframework.data.jpa.domain.Specification;
import org.springframework.util.StringUtils;

import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.UUID;

public class EventSpecification {

    private EventSpecification() {
    }

    public static Specification<Event> filterEvents(
            PublicationStatus publicationStatus,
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
            UUID organizationId
    ) {
        return (root, query, criteriaBuilder) -> {
            List<Predicate> predicates = new ArrayList<>();

            if (query != null) {
                query.distinct(true);
            }

            if (publicationStatus != null) {
                predicates.add(criteriaBuilder.equal(root.get("publicationStatus"), publicationStatus));
            }

            if (organizationId != null) {
                predicates.add(criteriaBuilder.equal(root.get("organization").get("id"), organizationId));
            }

            if (cityId != null) {
                predicates.add(criteriaBuilder.equal(root.get("city").get("id"), cityId));
            }

            if (categoryId != null) {
                Join<Event, Category> categoryJoin = root.join("categories", JoinType.INNER);
                predicates.add(criteriaBuilder.equal(categoryJoin.get("id"), categoryId));
            }

            if (format != null) {
                predicates.add(criteriaBuilder.equal(root.get("format"), format));
            }

            if (Boolean.TRUE.equals(freeOnly)) {
                predicates.add(criteriaBuilder.equal(root.get("isFree"), true));
            }

            if (Boolean.TRUE.equals(hasCertificate)) {
                predicates.add(criteriaBuilder.equal(root.get("hasCertificate"), true));
            }

            if (Boolean.TRUE.equals(hasPrizes)) {
                predicates.add(criteriaBuilder.equal(root.get("hasPrizes"), true));
            }

            if (audience != null) {
                Join<Event, TargetAudience> audienceJoin = root.join("targetAudiences", JoinType.INNER);
                predicates.add(criteriaBuilder.equal(audienceJoin, audience));
            }

            if (StringUtils.hasText(keyword)) {
                String pattern = "%" + keyword.toLowerCase().trim() + "%";
                Predicate titleMatch = criteriaBuilder.like(criteriaBuilder.lower(root.get("title")), pattern);
                Predicate descMatch = criteriaBuilder.like(criteriaBuilder.lower(root.get("description")), pattern);
                predicates.add(criteriaBuilder.or(titleMatch, descMatch));
            }

            if (startDateFrom != null) {
                predicates.add(criteriaBuilder.greaterThanOrEqualTo(root.get("startAt"), startDateFrom));
            }

            if (startDateTo != null) {
                predicates.add(criteriaBuilder.lessThanOrEqualTo(root.get("startAt"), startDateTo));
            }

            // Interval overlap: the event runs at some point within [activeFrom, activeTo).
            // Unlike startDateFrom/To, this also matches events that started earlier and are still ongoing.
            if (activeFrom != null) {
                predicates.add(criteriaBuilder.greaterThan(root.get("endAt"), activeFrom));
            }

            if (activeTo != null) {
                predicates.add(criteriaBuilder.lessThan(root.get("startAt"), activeTo));
            }

            if (Boolean.TRUE.equals(openRegistrationOnly)) {
                Instant now = Instant.now();
                Predicate deadlineNotExpired = criteriaBuilder.greaterThanOrEqualTo(root.get("registrationDeadline"), now);
                Predicate deadlineNull = criteriaBuilder.isNull(root.get("registrationDeadline"));
                predicates.add(criteriaBuilder.or(deadlineNotExpired, deadlineNull));
            }

            return criteriaBuilder.and(predicates.toArray(new Predicate[0]));
        };
    }
}

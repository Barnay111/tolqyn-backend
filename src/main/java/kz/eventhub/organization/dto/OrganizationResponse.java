package kz.eventhub.organization.dto;

import kz.eventhub.organization.VerificationStatus;

import java.time.Instant;
import java.util.UUID;

public record OrganizationResponse(
        UUID id,
        String name,
        String description,
        String contacts,
        VerificationStatus verificationStatus,
        UUID createdById,
        Instant createdAt
) {
}

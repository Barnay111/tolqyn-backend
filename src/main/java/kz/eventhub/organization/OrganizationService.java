package kz.eventhub.organization;

import kz.eventhub.common.exception.ResourceNotFoundException;
import kz.eventhub.organization.dto.CreateOrganizationRequest;
import kz.eventhub.organization.dto.OrganizationResponse;
import kz.eventhub.organization.mapper.OrganizationMapper;
import kz.eventhub.user.User;
import kz.eventhub.user.UserRepository;
import kz.eventhub.user.UserRole;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.Instant;
import java.util.List;
import java.util.UUID;
import java.util.stream.Collectors;

@Service
public class OrganizationService {

    private static final Logger log = LoggerFactory.getLogger(OrganizationService.class);

    private final OrganizationRepository organizationRepository;
    private final OrganizationMemberRepository organizationMemberRepository;
    private final UserRepository userRepository;
    private final OrganizationMapper organizationMapper;

    public OrganizationService(
            OrganizationRepository organizationRepository,
            OrganizationMemberRepository organizationMemberRepository,
            UserRepository userRepository,
            OrganizationMapper organizationMapper
    ) {
        this.organizationRepository = organizationRepository;
        this.organizationMemberRepository = organizationMemberRepository;
        this.userRepository = userRepository;
        this.organizationMapper = organizationMapper;
    }

    @Transactional
    public OrganizationResponse createOrganizationRequest(UUID userId, CreateOrganizationRequest request) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Пользователь", "id", userId));

        Instant now = Instant.now();
        Organization organization = Organization.builder()
                .id(UUID.randomUUID())
                .name(request.name().trim())
                .description(request.description().trim())
                .contacts(request.contacts() != null ? request.contacts().trim() : null)
                .verificationStatus(VerificationStatus.PENDING)
                .createdBy(user)
                .createdAt(now)
                .updatedAt(now)
                .build();

        organizationRepository.save(organization);

        OrganizationMember member = OrganizationMember.builder()
                .id(UUID.randomUUID())
                .organization(organization)
                .user(user)
                .role(OrganizationMemberRole.OWNER)
                .createdAt(now)
                .build();

        organizationMemberRepository.save(member);
        log.info("Submitted organization registration request: id={}, name={}, by user={}", organization.getId(), organization.getName(), userId);

        return organizationMapper.toResponse(organization);
    }

    @Transactional(readOnly = true)
    public List<OrganizationResponse> getMyOrganizations(UUID userId) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Пользователь", "id", userId));

        List<OrganizationMember> members = organizationMemberRepository.findByUser(user);
        List<Organization> orgs = members.stream()
                .map(OrganizationMember::getOrganization)
                .collect(Collectors.toList());

        return organizationMapper.toResponseList(orgs);
    }

    @Transactional
    public OrganizationResponse verifyOrganization(UUID organizationId, boolean approve) {
        Organization organization = organizationRepository.findById(organizationId)
                .orElseThrow(() -> new ResourceNotFoundException("Организация", "id", organizationId));

        VerificationStatus status = approve ? VerificationStatus.VERIFIED : VerificationStatus.REJECTED;
        organization.setVerificationStatus(status);
        organization.setUpdatedAt(Instant.now());

        if (approve) {
            User creator = organization.getCreatedBy();
            if (!creator.getRoles().contains(UserRole.ROLE_ORGANIZER)) {
                creator.getRoles().add(UserRole.ROLE_ORGANIZER);
                userRepository.save(creator);
            }
        }

        Organization updated = organizationRepository.save(organization);
        log.info("Updated organization verification status: id={}, status={}", organizationId, status);
        return organizationMapper.toResponse(updated);
    }

    @Transactional(readOnly = true)
    public List<OrganizationResponse> getPendingOrganizations() {
        List<Organization> pending = organizationRepository.findByVerificationStatus(VerificationStatus.PENDING);
        return organizationMapper.toResponseList(pending);
    }
}

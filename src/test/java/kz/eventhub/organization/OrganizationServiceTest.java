package kz.eventhub.organization;

import kz.eventhub.common.exception.ResourceNotFoundException;
import kz.eventhub.event.EventRepository;
import kz.eventhub.event.PublicationStatus;
import kz.eventhub.organization.dto.OrganizationProfileResponse;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.EnumSource;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.util.Optional;
import java.util.UUID;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class OrganizationServiceTest {

    @Mock
    private OrganizationRepository organizationRepository;

    @Mock
    private EventRepository eventRepository;

    @InjectMocks
    private OrganizationService organizationService;

    @Test
    @DisplayName("Публичный профиль подтверждённой организации содержит описание и число опубликованных событий")
    void getPublicProfile_Verified() {
        UUID orgId = UUID.randomUUID();
        Organization org = Organization.builder()
                .id(orgId).name("Kyzylorda Hub").description("IT-хаб").contacts("г. Кызылорда")
                .verificationStatus(VerificationStatus.VERIFIED).build();
        when(organizationRepository.findById(orgId)).thenReturn(Optional.of(org));
        when(eventRepository.countByOrganizationIdAndPublicationStatus(orgId, PublicationStatus.PUBLISHED)).thenReturn(3L);

        OrganizationProfileResponse profile = organizationService.getPublicProfile(orgId);

        assertEquals("Kyzylorda Hub", profile.name());
        assertEquals("IT-хаб", profile.description());
        assertEquals("г. Кызылорда", profile.contacts());
        assertEquals(3L, profile.publishedEventsCount());
    }

    @ParameterizedTest
    @EnumSource(value = VerificationStatus.class, names = {"PENDING", "REJECTED"})
    @DisplayName("Неподтверждённая организация в публичном профиле не видна (404)")
    void getPublicProfile_NotVerified_NotFound(VerificationStatus status) {
        UUID orgId = UUID.randomUUID();
        Organization org = Organization.builder().id(orgId).name("Org").verificationStatus(status).build();
        when(organizationRepository.findById(orgId)).thenReturn(Optional.of(org));

        assertThrows(ResourceNotFoundException.class, () -> organizationService.getPublicProfile(orgId));
    }
}

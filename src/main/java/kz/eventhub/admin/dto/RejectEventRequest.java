package kz.eventhub.admin.dto;

import jakarta.validation.constraints.NotBlank;

public record RejectEventRequest(
        @NotBlank(message = "Причина отклонения обязательна")
        String reason
) {
}

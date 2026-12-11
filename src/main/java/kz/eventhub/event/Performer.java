package kz.eventhub.event;

import jakarta.persistence.Column;
import jakarta.persistence.Embeddable;
import lombok.AllArgsConstructor;
import lombok.Getter;
import lombok.NoArgsConstructor;
import lombok.Setter;

/**
 * A person or group appearing at an event: the singer at a concert, a comedian, a speaker at a meetup.
 * Stored per event (event_performers), ordered by its position in the list.
 */
@Getter
@Setter
@NoArgsConstructor
@AllArgsConstructor
@Embeddable
public class Performer {

    @Column(nullable = false, length = 200)
    private String name;

    /** Free-form role shown under the name: «Певец», «Спикер», «Стендап-комик»… */
    @Column(length = 100)
    private String role;

    @Column(columnDefinition = "TEXT")
    private String description;

    @Column(name = "image_url", length = 1000)
    private String imageUrl;
}

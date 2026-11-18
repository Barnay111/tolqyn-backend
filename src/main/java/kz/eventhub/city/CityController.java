package kz.eventhub.city;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import kz.eventhub.city.dto.CityResponse;
import kz.eventhub.common.response.ApiResponse;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

@Tag(name = "Cities", description = "Управление и просмотр справочника городов")
@RestController
@RequestMapping("/api/v1/cities")
public class CityController {

    private final CityService cityService;

    public CityController(CityService cityService) {
        this.cityService = cityService;
    }

    @Operation(summary = "Получить список доступных городов")
    @GetMapping
    public ApiResponse<List<CityResponse>> getAllCities() {
        return ApiResponse.success(cityService.getAllCities());
    }
}

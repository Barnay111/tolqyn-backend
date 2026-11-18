package kz.eventhub.tag;

import kz.eventhub.tag.dto.TagResponse;
import kz.eventhub.tag.mapper.TagMapper;
import org.springframework.cache.annotation.Cacheable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;

@Service
public class TagService {

    private final TagRepository tagRepository;
    private final TagMapper tagMapper;

    public TagService(TagRepository tagRepository, TagMapper tagMapper) {
        this.tagRepository = tagRepository;
        this.tagMapper = tagMapper;
    }

    @Transactional(readOnly = true)
    @Cacheable(value = "tags")
    public List<TagResponse> getAllTags() {
        return tagMapper.toResponseList(tagRepository.findAll());
    }
}

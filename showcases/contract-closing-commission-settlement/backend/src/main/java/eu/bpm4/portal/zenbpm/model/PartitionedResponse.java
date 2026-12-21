package eu.bpm4.portal.zenbpm.model;

import com.fasterxml.jackson.annotation.JsonIgnoreProperties;
import lombok.Getter;
import lombok.Setter;

import java.util.List;

@Getter
@Setter
@JsonIgnoreProperties(ignoreUnknown = true)
public class PartitionedResponse<T> {

    private List<Partition<T>> partitions;
    private int totalCount;

    /** The items of all partitions on this page. */
    public List<T> allItems() {
        if (partitions == null) {
            return List.of();
        }
        return partitions.stream()
                .filter(p -> p.getItems() != null)
                .flatMap(p -> p.getItems().stream())
                .toList();
    }

    @Getter
    @Setter
    @JsonIgnoreProperties(ignoreUnknown = true)
    public static class Partition<T> {
        private List<T> items;
    }
}

// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class MediaReport extends TeaModel {
    @NameInMap("image_count")
    public Long imageCount;

    @NameInMap("video_count")
    public Long videoCount;

    @NameInMap("audio_count")
    public Long audioCount;

    @NameInMap("items")
    public java.util.List<MediaItem> items;

    public static MediaReport build(java.util.Map<String, ?> map) throws Exception {
        MediaReport self = new MediaReport();
        return TeaModel.build(map, self);
    }

    public MediaReport setImageCount(Long imageCount) {
        this.imageCount = imageCount;
        return this;
    }
    public Long getImageCount() {
        return this.imageCount;
    }

    public MediaReport setVideoCount(Long videoCount) {
        this.videoCount = videoCount;
        return this;
    }
    public Long getVideoCount() {
        return this.videoCount;
    }

    public MediaReport setAudioCount(Long audioCount) {
        this.audioCount = audioCount;
        return this;
    }
    public Long getAudioCount() {
        return this.audioCount;
    }

    public MediaReport setItems(java.util.List<MediaItem> items) {
        this.items = items;
        return this;
    }
    public java.util.List<MediaItem> getItems() {
        return this.items;
    }

}

// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class MediaItem extends TeaModel {
    @NameInMap("media_id")
    public String mediaId;

    @NameInMap("entity_id")
    public String entityId;

    @NameInMap("type")
    public String type;

    @NameInMap("media_url")
    public String mediaUrl;

    @NameInMap("media_caption")
    public String mediaCaption;

    @NameInMap("usable")
    public Boolean usable;

    @NameInMap("optimize")
    public String optimize;

    @NameInMap("eval_result")
    public String evalResult;

    @NameInMap("weight")
    public Long weight;

    @NameInMap("clips")
    public java.util.List<Clip> clips;

    public static MediaItem build(java.util.Map<String, ?> map) throws Exception {
        MediaItem self = new MediaItem();
        return TeaModel.build(map, self);
    }

    public MediaItem setMediaId(String mediaId) {
        this.mediaId = mediaId;
        return this;
    }
    public String getMediaId() {
        return this.mediaId;
    }

    public MediaItem setEntityId(String entityId) {
        this.entityId = entityId;
        return this;
    }
    public String getEntityId() {
        return this.entityId;
    }

    public MediaItem setType(String type) {
        this.type = type;
        return this;
    }
    public String getType() {
        return this.type;
    }

    public MediaItem setMediaUrl(String mediaUrl) {
        this.mediaUrl = mediaUrl;
        return this;
    }
    public String getMediaUrl() {
        return this.mediaUrl;
    }

    public MediaItem setMediaCaption(String mediaCaption) {
        this.mediaCaption = mediaCaption;
        return this;
    }
    public String getMediaCaption() {
        return this.mediaCaption;
    }

    public MediaItem setUsable(Boolean usable) {
        this.usable = usable;
        return this;
    }
    public Boolean getUsable() {
        return this.usable;
    }

    public MediaItem setOptimize(String optimize) {
        this.optimize = optimize;
        return this;
    }
    public String getOptimize() {
        return this.optimize;
    }

    public MediaItem setEvalResult(String evalResult) {
        this.evalResult = evalResult;
        return this;
    }
    public String getEvalResult() {
        return this.evalResult;
    }

    public MediaItem setWeight(Long weight) {
        this.weight = weight;
        return this;
    }
    public Long getWeight() {
        return this.weight;
    }

    public MediaItem setClips(java.util.List<Clip> clips) {
        this.clips = clips;
        return this;
    }
    public java.util.List<Clip> getClips() {
        return this.clips;
    }

}

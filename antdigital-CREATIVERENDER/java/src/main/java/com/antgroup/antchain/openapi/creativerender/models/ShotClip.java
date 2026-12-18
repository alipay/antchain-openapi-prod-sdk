// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class ShotClip extends TeaModel {
    @NameInMap("clip_id")
    public String clipId;

    @NameInMap("frame_url")
    public String frameUrl;

    public static ShotClip build(java.util.Map<String, ?> map) throws Exception {
        ShotClip self = new ShotClip();
        return TeaModel.build(map, self);
    }

    public ShotClip setClipId(String clipId) {
        this.clipId = clipId;
        return this;
    }
    public String getClipId() {
        return this.clipId;
    }

    public ShotClip setFrameUrl(String frameUrl) {
        this.frameUrl = frameUrl;
        return this;
    }
    public String getFrameUrl() {
        return this.frameUrl;
    }

}

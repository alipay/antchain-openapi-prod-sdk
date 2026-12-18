// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class Shot extends TeaModel {
    @NameInMap("shot_number")
    public Long shotNumber;

    @NameInMap("media_id")
    public String mediaId;

    @NameInMap("shot_detail")
    public String shotDetail;

    @NameInMap("clips")
    public java.util.List<ShotClip> clips;

    public static Shot build(java.util.Map<String, ?> map) throws Exception {
        Shot self = new Shot();
        return TeaModel.build(map, self);
    }

    public Shot setShotNumber(Long shotNumber) {
        this.shotNumber = shotNumber;
        return this;
    }
    public Long getShotNumber() {
        return this.shotNumber;
    }

    public Shot setMediaId(String mediaId) {
        this.mediaId = mediaId;
        return this;
    }
    public String getMediaId() {
        return this.mediaId;
    }

    public Shot setShotDetail(String shotDetail) {
        this.shotDetail = shotDetail;
        return this;
    }
    public String getShotDetail() {
        return this.shotDetail;
    }

    public Shot setClips(java.util.List<ShotClip> clips) {
        this.clips = clips;
        return this;
    }
    public java.util.List<ShotClip> getClips() {
        return this.clips;
    }

}

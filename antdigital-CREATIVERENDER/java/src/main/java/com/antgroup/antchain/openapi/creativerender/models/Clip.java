// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class Clip extends TeaModel {
    @NameInMap("clip_id")
    public String clipId;

    @NameInMap("frame_url")
    public String frameUrl;

    @NameInMap("in_sec")
    public Long inSec;

    @NameInMap("out_sec")
    public Long outSec;

    @NameInMap("caption")
    public String caption;

    @NameInMap("aes_score")
    public Long aesScore;

    @NameInMap("subject_tag")
    public String subjectTag;

    @NameInMap("cut_by")
    public String cutBy;

    public static Clip build(java.util.Map<String, ?> map) throws Exception {
        Clip self = new Clip();
        return TeaModel.build(map, self);
    }

    public Clip setClipId(String clipId) {
        this.clipId = clipId;
        return this;
    }
    public String getClipId() {
        return this.clipId;
    }

    public Clip setFrameUrl(String frameUrl) {
        this.frameUrl = frameUrl;
        return this;
    }
    public String getFrameUrl() {
        return this.frameUrl;
    }

    public Clip setInSec(Long inSec) {
        this.inSec = inSec;
        return this;
    }
    public Long getInSec() {
        return this.inSec;
    }

    public Clip setOutSec(Long outSec) {
        this.outSec = outSec;
        return this;
    }
    public Long getOutSec() {
        return this.outSec;
    }

    public Clip setCaption(String caption) {
        this.caption = caption;
        return this;
    }
    public String getCaption() {
        return this.caption;
    }

    public Clip setAesScore(Long aesScore) {
        this.aesScore = aesScore;
        return this;
    }
    public Long getAesScore() {
        return this.aesScore;
    }

    public Clip setSubjectTag(String subjectTag) {
        this.subjectTag = subjectTag;
        return this;
    }
    public String getSubjectTag() {
        return this.subjectTag;
    }

    public Clip setCutBy(String cutBy) {
        this.cutBy = cutBy;
        return this;
    }
    public String getCutBy() {
        return this.cutBy;
    }

}

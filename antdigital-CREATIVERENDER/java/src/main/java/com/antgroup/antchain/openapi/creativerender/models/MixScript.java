// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class MixScript extends TeaModel {
    @NameInMap("script_index")
    public Long scriptIndex;

    @NameInMap("summary")
    public String summary;

    @NameInMap("need_original")
    public Boolean needOriginal;

    @NameInMap("direction")
    public String direction;

    @NameInMap("shots")
    public java.util.List<Shot> shots;

    public static MixScript build(java.util.Map<String, ?> map) throws Exception {
        MixScript self = new MixScript();
        return TeaModel.build(map, self);
    }

    public MixScript setScriptIndex(Long scriptIndex) {
        this.scriptIndex = scriptIndex;
        return this;
    }
    public Long getScriptIndex() {
        return this.scriptIndex;
    }

    public MixScript setSummary(String summary) {
        this.summary = summary;
        return this;
    }
    public String getSummary() {
        return this.summary;
    }

    public MixScript setNeedOriginal(Boolean needOriginal) {
        this.needOriginal = needOriginal;
        return this;
    }
    public Boolean getNeedOriginal() {
        return this.needOriginal;
    }

    public MixScript setDirection(String direction) {
        this.direction = direction;
        return this;
    }
    public String getDirection() {
        return this.direction;
    }

    public MixScript setShots(java.util.List<Shot> shots) {
        this.shots = shots;
        return this;
    }
    public java.util.List<Shot> getShots() {
        return this.shots;
    }

}

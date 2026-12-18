// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class FailedScript extends TeaModel {
    @NameInMap("script_index")
    public Long scriptIndex;

    @NameInMap("status")
    public String status;

    @NameInMap("error_message")
    public String errorMessage;

    public static FailedScript build(java.util.Map<String, ?> map) throws Exception {
        FailedScript self = new FailedScript();
        return TeaModel.build(map, self);
    }

    public FailedScript setScriptIndex(Long scriptIndex) {
        this.scriptIndex = scriptIndex;
        return this;
    }
    public Long getScriptIndex() {
        return this.scriptIndex;
    }

    public FailedScript setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public FailedScript setErrorMessage(String errorMessage) {
        this.errorMessage = errorMessage;
        return this;
    }
    public String getErrorMessage() {
        return this.errorMessage;
    }

}

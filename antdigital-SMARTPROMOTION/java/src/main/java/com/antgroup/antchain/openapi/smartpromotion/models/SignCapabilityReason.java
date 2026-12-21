// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.smartpromotion.models;

import com.aliyun.tea.*;

public class SignCapabilityReason extends TeaModel {
    // 能力编码
    /**
     * <strong>example:</strong>
     * <p>IDENTITY_MATCH</p>
     */
    @NameInMap("capability_code")
    @Validation(required = true)
    public String capabilityCode;

    // 命中原因，仅排查用
    /**
     * <strong>example:</strong>
     * <p>TENANT_WHITELIST</p>
     */
    @NameInMap("reason")
    public String reason;

    public static SignCapabilityReason build(java.util.Map<String, ?> map) throws Exception {
        SignCapabilityReason self = new SignCapabilityReason();
        return TeaModel.build(map, self);
    }

    public SignCapabilityReason setCapabilityCode(String capabilityCode) {
        this.capabilityCode = capabilityCode;
        return this;
    }
    public String getCapabilityCode() {
        return this.capabilityCode;
    }

    public SignCapabilityReason setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}

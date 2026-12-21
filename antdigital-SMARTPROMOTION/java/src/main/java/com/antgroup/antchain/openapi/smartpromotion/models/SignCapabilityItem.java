// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.smartpromotion.models;

import com.aliyun.tea.*;

public class SignCapabilityItem extends TeaModel {
    // 能力编码
    /**
     * <strong>example:</strong>
     * <p>IDENTITY_MATCH</p>
     */
    @NameInMap("capability_code")
    @Validation(required = true)
    public String capabilityCode;

    // 是否开启
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("enabled")
    @Validation(required = true)
    public Boolean enabled;

    public static SignCapabilityItem build(java.util.Map<String, ?> map) throws Exception {
        SignCapabilityItem self = new SignCapabilityItem();
        return TeaModel.build(map, self);
    }

    public SignCapabilityItem setCapabilityCode(String capabilityCode) {
        this.capabilityCode = capabilityCode;
        return this;
    }
    public String getCapabilityCode() {
        return this.capabilityCode;
    }

    public SignCapabilityItem setEnabled(Boolean enabled) {
        this.enabled = enabled;
        return this;
    }
    public Boolean getEnabled() {
        return this.enabled;
    }

}

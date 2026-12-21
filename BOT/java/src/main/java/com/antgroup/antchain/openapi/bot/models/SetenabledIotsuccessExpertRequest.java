// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class SetenabledIotsuccessExpertRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 云实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 专家插件ID
    @NameInMap("expert_id")
    @Validation(required = true)
    public String expertId;

    // 更新时携带的乐观修订号
    @NameInMap("expected_revision")
    @Validation(required = true)
    public String expectedRevision;

    // 是否启用
    @NameInMap("enabled")
    @Validation(required = true)
    public Boolean enabled;

    public static SetenabledIotsuccessExpertRequest build(java.util.Map<String, ?> map) throws Exception {
        SetenabledIotsuccessExpertRequest self = new SetenabledIotsuccessExpertRequest();
        return TeaModel.build(map, self);
    }

    public SetenabledIotsuccessExpertRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public SetenabledIotsuccessExpertRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public SetenabledIotsuccessExpertRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public SetenabledIotsuccessExpertRequest setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public SetenabledIotsuccessExpertRequest setExpectedRevision(String expectedRevision) {
        this.expectedRevision = expectedRevision;
        return this;
    }
    public String getExpectedRevision() {
        return this.expectedRevision;
    }

    public SetenabledIotsuccessExpertRequest setEnabled(Boolean enabled) {
        this.enabled = enabled;
        return this;
    }
    public Boolean getEnabled() {
        return this.enabled;
    }

}

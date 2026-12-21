// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class SetenabledBlockchainBotIotsuccessExpertRequest extends TeaModel {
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

    public static SetenabledBlockchainBotIotsuccessExpertRequest build(java.util.Map<String, ?> map) throws Exception {
        SetenabledBlockchainBotIotsuccessExpertRequest self = new SetenabledBlockchainBotIotsuccessExpertRequest();
        return TeaModel.build(map, self);
    }

    public SetenabledBlockchainBotIotsuccessExpertRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public SetenabledBlockchainBotIotsuccessExpertRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public SetenabledBlockchainBotIotsuccessExpertRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public SetenabledBlockchainBotIotsuccessExpertRequest setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public SetenabledBlockchainBotIotsuccessExpertRequest setExpectedRevision(String expectedRevision) {
        this.expectedRevision = expectedRevision;
        return this;
    }
    public String getExpectedRevision() {
        return this.expectedRevision;
    }

    public SetenabledBlockchainBotIotsuccessExpertRequest setEnabled(Boolean enabled) {
        this.enabled = enabled;
        return this;
    }
    public Boolean getEnabled() {
        return this.enabled;
    }

}

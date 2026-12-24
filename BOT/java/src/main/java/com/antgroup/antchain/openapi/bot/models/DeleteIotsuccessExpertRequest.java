// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class DeleteIotsuccessExpertRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 云实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 待删除的客户专家ID
    @NameInMap("expert_id")
    @Validation(required = true)
    public String expertId;

    // 乐观修订号，必须与专家当前修订一致
    @NameInMap("expected_revision")
    @Validation(required = true)
    public String expectedRevision;

    public static DeleteIotsuccessExpertRequest build(java.util.Map<String, ?> map) throws Exception {
        DeleteIotsuccessExpertRequest self = new DeleteIotsuccessExpertRequest();
        return TeaModel.build(map, self);
    }

    public DeleteIotsuccessExpertRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public DeleteIotsuccessExpertRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public DeleteIotsuccessExpertRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public DeleteIotsuccessExpertRequest setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public DeleteIotsuccessExpertRequest setExpectedRevision(String expectedRevision) {
        this.expectedRevision = expectedRevision;
        return this;
    }
    public String getExpectedRevision() {
        return this.expectedRevision;
    }

}

// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class InitKyaEvaluationRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 评测id
    @NameInMap("evaluation_id")
    @Validation(required = true)
    public String evaluationId;

    // 参与考试的agent did
    @NameInMap("agent_did")
    @Validation(required = true)
    public String agentDid;

    // 开始时间
    @NameInMap("start_time")
    @Validation(required = true)
    public String startTime;

    public static InitKyaEvaluationRequest build(java.util.Map<String, ?> map) throws Exception {
        InitKyaEvaluationRequest self = new InitKyaEvaluationRequest();
        return TeaModel.build(map, self);
    }

    public InitKyaEvaluationRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public InitKyaEvaluationRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public InitKyaEvaluationRequest setEvaluationId(String evaluationId) {
        this.evaluationId = evaluationId;
        return this;
    }
    public String getEvaluationId() {
        return this.evaluationId;
    }

    public InitKyaEvaluationRequest setAgentDid(String agentDid) {
        this.agentDid = agentDid;
        return this;
    }
    public String getAgentDid() {
        return this.agentDid;
    }

    public InitKyaEvaluationRequest setStartTime(String startTime) {
        this.startTime = startTime;
        return this;
    }
    public String getStartTime() {
        return this.startTime;
    }

}

// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class QueryKyaLtwooverviewRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 需要查询 L2 总览的 Agent DID
    @NameInMap("agent_did")
    @Validation(required = true)
    public String agentDid;

    // 时间范围：ALL 为所有已保存数据，7D 为包含今天的近 7 个上海自然日，按 Session 最近观测时间筛选；默认 ALL
    @NameInMap("period")
    public String period;

    public static QueryKyaLtwooverviewRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryKyaLtwooverviewRequest self = new QueryKyaLtwooverviewRequest();
        return TeaModel.build(map, self);
    }

    public QueryKyaLtwooverviewRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryKyaLtwooverviewRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryKyaLtwooverviewRequest setAgentDid(String agentDid) {
        this.agentDid = agentDid;
        return this;
    }
    public String getAgentDid() {
        return this.agentDid;
    }

    public QueryKyaLtwooverviewRequest setPeriod(String period) {
        this.period = period;
        return this;
    }
    public String getPeriod() {
        return this.period;
    }

}

// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class QueryKyaLtworeviewdetailRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 审核事项所属 Agent DID
    @NameInMap("agent_did")
    @Validation(required = true)
    public String agentDid;

    // 需要查询的审核事项唯一标识
    @NameInMap("review_id")
    @Validation(required = true)
    public String reviewId;

    public static QueryKyaLtworeviewdetailRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryKyaLtworeviewdetailRequest self = new QueryKyaLtworeviewdetailRequest();
        return TeaModel.build(map, self);
    }

    public QueryKyaLtworeviewdetailRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryKyaLtworeviewdetailRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryKyaLtworeviewdetailRequest setAgentDid(String agentDid) {
        this.agentDid = agentDid;
        return this;
    }
    public String getAgentDid() {
        return this.agentDid;
    }

    public QueryKyaLtworeviewdetailRequest setReviewId(String reviewId) {
        this.reviewId = reviewId;
        return this;
    }
    public String getReviewId() {
        return this.reviewId;
    }

}

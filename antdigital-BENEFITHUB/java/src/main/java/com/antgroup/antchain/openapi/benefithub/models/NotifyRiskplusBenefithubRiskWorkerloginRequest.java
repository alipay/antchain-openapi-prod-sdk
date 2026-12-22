// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.benefithub.models;

import com.aliyun.tea.*;

public class NotifyRiskplusBenefithubRiskWorkerloginRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 已授权的商品编码
    @NameInMap("commodity_code")
    @Validation(required = true)
    public String commodityCode;

    // 已授权的产品编码
    @NameInMap("product_code")
    @Validation(required = true)
    public String productCode;

    // 决策工作者用户id，渠道下唯一
    @NameInMap("decision_worker_id")
    @Validation(required = true)
    public String decisionWorkerId;

    // 额外的扩展参数
    @NameInMap("extra_params")
    public String extraParams;

    public static NotifyRiskplusBenefithubRiskWorkerloginRequest build(java.util.Map<String, ?> map) throws Exception {
        NotifyRiskplusBenefithubRiskWorkerloginRequest self = new NotifyRiskplusBenefithubRiskWorkerloginRequest();
        return TeaModel.build(map, self);
    }

    public NotifyRiskplusBenefithubRiskWorkerloginRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public NotifyRiskplusBenefithubRiskWorkerloginRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public NotifyRiskplusBenefithubRiskWorkerloginRequest setCommodityCode(String commodityCode) {
        this.commodityCode = commodityCode;
        return this;
    }
    public String getCommodityCode() {
        return this.commodityCode;
    }

    public NotifyRiskplusBenefithubRiskWorkerloginRequest setProductCode(String productCode) {
        this.productCode = productCode;
        return this;
    }
    public String getProductCode() {
        return this.productCode;
    }

    public NotifyRiskplusBenefithubRiskWorkerloginRequest setDecisionWorkerId(String decisionWorkerId) {
        this.decisionWorkerId = decisionWorkerId;
        return this;
    }
    public String getDecisionWorkerId() {
        return this.decisionWorkerId;
    }

    public NotifyRiskplusBenefithubRiskWorkerloginRequest setExtraParams(String extraParams) {
        this.extraParams = extraParams;
        return this;
    }
    public String getExtraParams() {
        return this.extraParams;
    }

}

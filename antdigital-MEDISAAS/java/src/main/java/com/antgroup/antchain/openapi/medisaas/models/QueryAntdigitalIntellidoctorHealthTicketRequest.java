// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.medisaas.models;

import com.aliyun.tea.*;

public class QueryAntdigitalIntellidoctorHealthTicketRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 租户code
    @NameInMap("custom_code")
    @Validation(required = true)
    public String customCode;

    // 用户ID
    @NameInMap("user_id")
    @Validation(required = true)
    public String userId;

    public static QueryAntdigitalIntellidoctorHealthTicketRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryAntdigitalIntellidoctorHealthTicketRequest self = new QueryAntdigitalIntellidoctorHealthTicketRequest();
        return TeaModel.build(map, self);
    }

    public QueryAntdigitalIntellidoctorHealthTicketRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryAntdigitalIntellidoctorHealthTicketRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryAntdigitalIntellidoctorHealthTicketRequest setCustomCode(String customCode) {
        this.customCode = customCode;
        return this;
    }
    public String getCustomCode() {
        return this.customCode;
    }

    public QueryAntdigitalIntellidoctorHealthTicketRequest setUserId(String userId) {
        this.userId = userId;
        return this;
    }
    public String getUserId() {
        return this.userId;
    }

}

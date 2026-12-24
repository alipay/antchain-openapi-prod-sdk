// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class PublishBlockchainBotUcAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 手机号，支持 +86 前缀或 11 位大陆手机号，≤16 字符
    @NameInMap("phone")
    @Validation(required = true)
    public String phone;

    // 登录流程号，≤128 字符；同一流程内验证码才有效
    @NameInMap("login_flow")
    @Validation(required = true)
    public String loginFlow;

    public static PublishBlockchainBotUcAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        PublishBlockchainBotUcAuthRequest self = new PublishBlockchainBotUcAuthRequest();
        return TeaModel.build(map, self);
    }

    public PublishBlockchainBotUcAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PublishBlockchainBotUcAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public PublishBlockchainBotUcAuthRequest setPhone(String phone) {
        this.phone = phone;
        return this;
    }
    public String getPhone() {
        return this.phone;
    }

    public PublishBlockchainBotUcAuthRequest setLoginFlow(String loginFlow) {
        this.loginFlow = loginFlow;
        return this;
    }
    public String getLoginFlow() {
        return this.loginFlow;
    }

}

// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class LogoutUcAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 要撤销的个人会话凭据，≤128 字符
    @NameInMap("consumer_token")
    @Validation(required = true)
    public String consumerToken;

    public static LogoutUcAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        LogoutUcAuthRequest self = new LogoutUcAuthRequest();
        return TeaModel.build(map, self);
    }

    public LogoutUcAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public LogoutUcAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public LogoutUcAuthRequest setConsumerToken(String consumerToken) {
        this.consumerToken = consumerToken;
        return this;
    }
    public String getConsumerToken() {
        return this.consumerToken;
    }

}

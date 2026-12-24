// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ExecBlockchainBotUcAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 厂商签发的短时 RS256 JWT，≤8192 字符
    @NameInMap("ticket")
    @Validation(required = true)
    public String ticket;

    public static ExecBlockchainBotUcAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        ExecBlockchainBotUcAuthRequest self = new ExecBlockchainBotUcAuthRequest();
        return TeaModel.build(map, self);
    }

    public ExecBlockchainBotUcAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ExecBlockchainBotUcAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ExecBlockchainBotUcAuthRequest setTicket(String ticket) {
        this.ticket = ticket;
        return this;
    }
    public String getTicket() {
        return this.ticket;
    }

}

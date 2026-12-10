// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class QueryAideviceBatchresetRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 设备id
    @NameInMap("device_ids")
    @Validation(required = true)
    public java.util.List<String> deviceIds;

    public static QueryAideviceBatchresetRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryAideviceBatchresetRequest self = new QueryAideviceBatchresetRequest();
        return TeaModel.build(map, self);
    }

    public QueryAideviceBatchresetRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryAideviceBatchresetRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryAideviceBatchresetRequest setDeviceIds(java.util.List<String> deviceIds) {
        this.deviceIds = deviceIds;
        return this;
    }
    public java.util.List<String> getDeviceIds() {
        return this.deviceIds;
    }

}

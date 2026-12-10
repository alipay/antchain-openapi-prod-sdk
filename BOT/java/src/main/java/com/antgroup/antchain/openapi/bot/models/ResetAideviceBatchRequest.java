// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ResetAideviceBatchRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 需要重置的设备Id集合
    @NameInMap("device_ids")
    @Validation(required = true)
    public java.util.List<String> deviceIds;

    // 重置类型：CLOUD_ONLY / CLOUD_AND_HARDWARE
    @NameInMap("reset_type")
    @Validation(required = true)
    public String resetType;

    public static ResetAideviceBatchRequest build(java.util.Map<String, ?> map) throws Exception {
        ResetAideviceBatchRequest self = new ResetAideviceBatchRequest();
        return TeaModel.build(map, self);
    }

    public ResetAideviceBatchRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ResetAideviceBatchRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ResetAideviceBatchRequest setDeviceIds(java.util.List<String> deviceIds) {
        this.deviceIds = deviceIds;
        return this;
    }
    public java.util.List<String> getDeviceIds() {
        return this.deviceIds;
    }

    public ResetAideviceBatchRequest setResetType(String resetType) {
        this.resetType = resetType;
        return this;
    }
    public String getResetType() {
        return this.resetType;
    }

}

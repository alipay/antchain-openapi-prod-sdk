// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BindIotxDevicesRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 个人会话凭据，≤128 字符
    @NameInMap("consumer_token")
    @Validation(required = true)
    public String consumerToken;

    // 幂等操作号，≤128 字符
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 信任设备 ID，≤128 字符；与 trustProductKey+deviceName 二选一
    @NameInMap("trust_device_id")
    public String trustDeviceId;

    // 信任产品 Key，≤128 字符；需与 deviceName 同时传
    @NameInMap("trust_product_key")
    @Validation(required = true)
    public String trustProductKey;

    // 设备名称，≤255 字符；需与 trustProductKey 同时传
    @NameInMap("device_name")
    @Validation(required = true)
    public String deviceName;

    public static BindIotxDevicesRequest build(java.util.Map<String, ?> map) throws Exception {
        BindIotxDevicesRequest self = new BindIotxDevicesRequest();
        return TeaModel.build(map, self);
    }

    public BindIotxDevicesRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public BindIotxDevicesRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public BindIotxDevicesRequest setConsumerToken(String consumerToken) {
        this.consumerToken = consumerToken;
        return this;
    }
    public String getConsumerToken() {
        return this.consumerToken;
    }

    public BindIotxDevicesRequest setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BindIotxDevicesRequest setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BindIotxDevicesRequest setTrustProductKey(String trustProductKey) {
        this.trustProductKey = trustProductKey;
        return this;
    }
    public String getTrustProductKey() {
        return this.trustProductKey;
    }

    public BindIotxDevicesRequest setDeviceName(String deviceName) {
        this.deviceName = deviceName;
        return this;
    }
    public String getDeviceName() {
        return this.deviceName;
    }

}

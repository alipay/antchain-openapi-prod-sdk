// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class UnbindIotxDevicesRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 个人会话凭据，≤128 字符
    @NameInMap("consumer_token")
    @Validation(required = true)
    public String consumerToken;

    // 信任设备 ID，≤128 字符
    @NameInMap("trust_device_id")
    @Validation(required = true)
    public String trustDeviceId;

    // 幂等操作号，≤128 字符
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 当前绑定版本，必须与 bindingVersion 一致
    @NameInMap("expected_version")
    @Validation(required = true)
    public String expectedVersion;

    public static UnbindIotxDevicesRequest build(java.util.Map<String, ?> map) throws Exception {
        UnbindIotxDevicesRequest self = new UnbindIotxDevicesRequest();
        return TeaModel.build(map, self);
    }

    public UnbindIotxDevicesRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UnbindIotxDevicesRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UnbindIotxDevicesRequest setConsumerToken(String consumerToken) {
        this.consumerToken = consumerToken;
        return this;
    }
    public String getConsumerToken() {
        return this.consumerToken;
    }

    public UnbindIotxDevicesRequest setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public UnbindIotxDevicesRequest setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public UnbindIotxDevicesRequest setExpectedVersion(String expectedVersion) {
        this.expectedVersion = expectedVersion;
        return this;
    }
    public String getExpectedVersion() {
        return this.expectedVersion;
    }

}

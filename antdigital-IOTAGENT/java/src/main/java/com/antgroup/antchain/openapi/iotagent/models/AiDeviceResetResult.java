// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class AiDeviceResetResult extends TeaModel {
    // 重置id
    /**
     * <strong>example:</strong>
     * <p>11223344556778899</p>
     */
    @NameInMap("reset_id")
    @Validation(required = true)
    public String resetId;

    // 终态/受理状态：CLOUD_CLEARED / PENDING_PUSH / FAILED
    /**
     * <strong>example:</strong>
     * <p>CLOUD_CLEARED</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 设备id
    /**
     * <strong>example:</strong>
     * <p>11223344556778899</p>
     */
    @NameInMap("device_id")
    @Validation(required = true)
    public String deviceId;

    // 处理信息描述
    /**
     * <strong>example:</strong>
     * <p>处理信息描述</p>
     */
    @NameInMap("message")
    public String message;

    public static AiDeviceResetResult build(java.util.Map<String, ?> map) throws Exception {
        AiDeviceResetResult self = new AiDeviceResetResult();
        return TeaModel.build(map, self);
    }

    public AiDeviceResetResult setResetId(String resetId) {
        this.resetId = resetId;
        return this;
    }
    public String getResetId() {
        return this.resetId;
    }

    public AiDeviceResetResult setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public AiDeviceResetResult setDeviceId(String deviceId) {
        this.deviceId = deviceId;
        return this;
    }
    public String getDeviceId() {
        return this.deviceId;
    }

    public AiDeviceResetResult setMessage(String message) {
        this.message = message;
        return this;
    }
    public String getMessage() {
        return this.message;
    }

}

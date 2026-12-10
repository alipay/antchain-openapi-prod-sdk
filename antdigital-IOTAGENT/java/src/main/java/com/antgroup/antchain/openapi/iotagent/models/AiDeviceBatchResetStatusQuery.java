// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class AiDeviceBatchResetStatusQuery extends TeaModel {
    // 设备Id
    /**
     * <strong>example:</strong>
     * <p>11223344556778899</p>
     */
    @NameInMap("device_id")
    @Validation(required = true)
    public String deviceId;

    // 重置id
    /**
     * <strong>example:</strong>
     * <p>重置id</p>
     */
    @NameInMap("reset_id")
    @Validation(required = true)
    public String resetId;

    public static AiDeviceBatchResetStatusQuery build(java.util.Map<String, ?> map) throws Exception {
        AiDeviceBatchResetStatusQuery self = new AiDeviceBatchResetStatusQuery();
        return TeaModel.build(map, self);
    }

    public AiDeviceBatchResetStatusQuery setDeviceId(String deviceId) {
        this.deviceId = deviceId;
        return this;
    }
    public String getDeviceId() {
        return this.deviceId;
    }

    public AiDeviceBatchResetStatusQuery setResetId(String resetId) {
        this.resetId = resetId;
        return this;
    }
    public String getResetId() {
        return this.resetId;
    }

}

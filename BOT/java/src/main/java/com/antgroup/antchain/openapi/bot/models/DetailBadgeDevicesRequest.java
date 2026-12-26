// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class DetailBadgeDevicesRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标客户租户 ID，长度 1–128
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 操作人 ID，长度 1–128
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 访问模式：ADMIN、SELF 或 PREVIEW；ADMIN 禁传员工 ID，SELF 和 PREVIEW 必传且须等于操作人 ID
    @NameInMap("mode")
    @Validation(required = true)
    public String mode;

    // 员工 ID，长度 1–128；SELF 和 PREVIEW 必传且须等于 operator_id，ADMIN 禁传
    @NameInMap("employee_id")
    public String employeeId;

    // 可信设备 ID，长度 1–128；与 device_name（SN）必选其一，重号拒绝
    @NameInMap("trust_device_id")
    public String trustDeviceId;

    // 设备名称（SN），长度1–128；与 trust_device_id 必选其一，重号拒绝
    @NameInMap("device_name")
    public String deviceName;

    // 可信产品 Key，长度1–128
    @NameInMap("trust_product_key")
    public String trustProductKey;

    public static DetailBadgeDevicesRequest build(java.util.Map<String, ?> map) throws Exception {
        DetailBadgeDevicesRequest self = new DetailBadgeDevicesRequest();
        return TeaModel.build(map, self);
    }

    public DetailBadgeDevicesRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public DetailBadgeDevicesRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public DetailBadgeDevicesRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public DetailBadgeDevicesRequest setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public DetailBadgeDevicesRequest setMode(String mode) {
        this.mode = mode;
        return this;
    }
    public String getMode() {
        return this.mode;
    }

    public DetailBadgeDevicesRequest setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public DetailBadgeDevicesRequest setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public DetailBadgeDevicesRequest setDeviceName(String deviceName) {
        this.deviceName = deviceName;
        return this;
    }
    public String getDeviceName() {
        return this.deviceName;
    }

    public DetailBadgeDevicesRequest setTrustProductKey(String trustProductKey) {
        this.trustProductKey = trustProductKey;
        return this;
    }
    public String getTrustProductKey() {
        return this.trustProductKey;
    }

}

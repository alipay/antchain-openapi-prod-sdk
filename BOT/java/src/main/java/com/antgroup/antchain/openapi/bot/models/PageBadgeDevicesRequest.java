// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class PageBadgeDevicesRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标租户 ID，长度 1–128 字符
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 操作员 ID，长度 1–128 字符
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 查询模式：ADMIN 或 SELF。SELF 必传 employee_id 且等于 operator_id；ADMIN 禁传 employee_id
    @NameInMap("mode")
    @Validation(required = true)
    public String mode;

    // 员工 ID，长度 1–128 字符；SELF 必传且等于 operator_id，ADMIN 禁传
    @NameInMap("employee_id")
    public String employeeId;

    // 可信产品 Key，长度 1–128 字符
    @NameInMap("trust_product_key")
    public String trustProductKey;

    // 设备名称（SN），长度 1–128 字符，按 SN 精确匹配
    @NameInMap("device_name")
    public String deviceName;

    // 页码，正 int32，默认 1
    @NameInMap("current")
    public String current;

    // 每页条数，范围 1–100，默认 10
    @NameInMap("page_size")
    public String pageSize;

    public static PageBadgeDevicesRequest build(java.util.Map<String, ?> map) throws Exception {
        PageBadgeDevicesRequest self = new PageBadgeDevicesRequest();
        return TeaModel.build(map, self);
    }

    public PageBadgeDevicesRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PageBadgeDevicesRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public PageBadgeDevicesRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public PageBadgeDevicesRequest setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public PageBadgeDevicesRequest setMode(String mode) {
        this.mode = mode;
        return this;
    }
    public String getMode() {
        return this.mode;
    }

    public PageBadgeDevicesRequest setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public PageBadgeDevicesRequest setTrustProductKey(String trustProductKey) {
        this.trustProductKey = trustProductKey;
        return this;
    }
    public String getTrustProductKey() {
        return this.trustProductKey;
    }

    public PageBadgeDevicesRequest setDeviceName(String deviceName) {
        this.deviceName = deviceName;
        return this;
    }
    public String getDeviceName() {
        return this.deviceName;
    }

    public PageBadgeDevicesRequest setCurrent(String current) {
        this.current = current;
        return this;
    }
    public String getCurrent() {
        return this.current;
    }

    public PageBadgeDevicesRequest setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

}

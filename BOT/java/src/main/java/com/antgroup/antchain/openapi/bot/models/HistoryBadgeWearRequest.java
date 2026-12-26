// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class HistoryBadgeWearRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标租户 ID，长度 1–128
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 操作者 ID，长度 1–128
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 可信设备 ID，长度 1–128
    @NameInMap("trust_device_id")
    @Validation(required = true)
    public String trustDeviceId;

    // 查询起始时间，非负 int64，Unix 毫秒；须小于 end_at
    @NameInMap("start_at")
    @Validation(required = true)
    public String startAt;

    // 查询结束时间，正 int64，Unix 毫秒；须大于 start_at
    @NameInMap("end_at")
    @Validation(required = true)
    public String endAt;

    // 页码，正 int32，默认 1
    @NameInMap("current")
    public String current;

    // 每页条数，范围 1–100，默认 10
    @NameInMap("page_size")
    public String pageSize;

    public static HistoryBadgeWearRequest build(java.util.Map<String, ?> map) throws Exception {
        HistoryBadgeWearRequest self = new HistoryBadgeWearRequest();
        return TeaModel.build(map, self);
    }

    public HistoryBadgeWearRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public HistoryBadgeWearRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public HistoryBadgeWearRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public HistoryBadgeWearRequest setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public HistoryBadgeWearRequest setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public HistoryBadgeWearRequest setStartAt(String startAt) {
        this.startAt = startAt;
        return this;
    }
    public String getStartAt() {
        return this.startAt;
    }

    public HistoryBadgeWearRequest setEndAt(String endAt) {
        this.endAt = endAt;
        return this;
    }
    public String getEndAt() {
        return this.endAt;
    }

    public HistoryBadgeWearRequest setCurrent(String current) {
        this.current = current;
        return this;
    }
    public String getCurrent() {
        return this.current;
    }

    public HistoryBadgeWearRequest setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

}

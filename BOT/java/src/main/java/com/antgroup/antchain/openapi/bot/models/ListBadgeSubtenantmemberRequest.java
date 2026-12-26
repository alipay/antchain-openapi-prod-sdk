// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ListBadgeSubtenantmemberRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标直属客户租户 ID，长度 1–128；须为当前就绪的直属客户
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 外部用户 ID，长度 1–128；按此值精确筛选
    @NameInMap("external_user_id")
    public String externalUserId;

    // 页码，1–100000，默认 1
    @NameInMap("page")
    public String page;

    // 每页条数，1–100，默认 20
    @NameInMap("page_size")
    public String pageSize;

    public static ListBadgeSubtenantmemberRequest build(java.util.Map<String, ?> map) throws Exception {
        ListBadgeSubtenantmemberRequest self = new ListBadgeSubtenantmemberRequest();
        return TeaModel.build(map, self);
    }

    public ListBadgeSubtenantmemberRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ListBadgeSubtenantmemberRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ListBadgeSubtenantmemberRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public ListBadgeSubtenantmemberRequest setExternalUserId(String externalUserId) {
        this.externalUserId = externalUserId;
        return this;
    }
    public String getExternalUserId() {
        return this.externalUserId;
    }

    public ListBadgeSubtenantmemberRequest setPage(String page) {
        this.page = page;
        return this;
    }
    public String getPage() {
        return this.page;
    }

    public ListBadgeSubtenantmemberRequest setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

}

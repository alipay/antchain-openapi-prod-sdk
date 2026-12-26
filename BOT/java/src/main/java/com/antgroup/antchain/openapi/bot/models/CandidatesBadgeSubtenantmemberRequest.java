// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class CandidatesBadgeSubtenantmemberRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 直属客户租户 ID，长度 1–128；客户须当前就绪
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 候选成员搜索关键词，长度 1–128
    @NameInMap("keyword")
    public String keyword;

    // 页码，范围 1–100000，默认 1
    @NameInMap("page")
    public String page;

    // 每页数量，范围 1–100，默认 20
    @NameInMap("page_size")
    public String pageSize;

    public static CandidatesBadgeSubtenantmemberRequest build(java.util.Map<String, ?> map) throws Exception {
        CandidatesBadgeSubtenantmemberRequest self = new CandidatesBadgeSubtenantmemberRequest();
        return TeaModel.build(map, self);
    }

    public CandidatesBadgeSubtenantmemberRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CandidatesBadgeSubtenantmemberRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CandidatesBadgeSubtenantmemberRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public CandidatesBadgeSubtenantmemberRequest setKeyword(String keyword) {
        this.keyword = keyword;
        return this;
    }
    public String getKeyword() {
        return this.keyword;
    }

    public CandidatesBadgeSubtenantmemberRequest setPage(String page) {
        this.page = page;
        return this;
    }
    public String getPage() {
        return this.page;
    }

    public CandidatesBadgeSubtenantmemberRequest setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

}

// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ListBadgeSubtenantRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 查询关键词，匹配租户 ID 或名称，长度 1–128
    @NameInMap("keyword")
    public String keyword;

    // 页码，范围 1–100000，默认 1
    @NameInMap("page")
    public String page;

    // 每页条数，范围 1–100，默认 20
    @NameInMap("page_size")
    public String pageSize;

    public static ListBadgeSubtenantRequest build(java.util.Map<String, ?> map) throws Exception {
        ListBadgeSubtenantRequest self = new ListBadgeSubtenantRequest();
        return TeaModel.build(map, self);
    }

    public ListBadgeSubtenantRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ListBadgeSubtenantRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ListBadgeSubtenantRequest setKeyword(String keyword) {
        this.keyword = keyword;
        return this;
    }
    public String getKeyword() {
        return this.keyword;
    }

    public ListBadgeSubtenantRequest setPage(String page) {
        this.page = page;
        return this;
    }
    public String getPage() {
        return this.page;
    }

    public ListBadgeSubtenantRequest setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

}

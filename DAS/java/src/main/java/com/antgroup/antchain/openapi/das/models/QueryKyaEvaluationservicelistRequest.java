// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class QueryKyaEvaluationservicelistRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 评测服务名称
    @NameInMap("name")
    public String name;

    // 评测服务类型
    @NameInMap("evaluation_type")
    public String evaluationType;

    // 评测提供方did
    @NameInMap("provider_did")
    public String providerDid;

    // 页号
    @NameInMap("page_num")
    public Long pageNum;

    // 每页大小
    @NameInMap("page_size")
    public Long pageSize;

    public static QueryKyaEvaluationservicelistRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryKyaEvaluationservicelistRequest self = new QueryKyaEvaluationservicelistRequest();
        return TeaModel.build(map, self);
    }

    public QueryKyaEvaluationservicelistRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryKyaEvaluationservicelistRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryKyaEvaluationservicelistRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public QueryKyaEvaluationservicelistRequest setEvaluationType(String evaluationType) {
        this.evaluationType = evaluationType;
        return this;
    }
    public String getEvaluationType() {
        return this.evaluationType;
    }

    public QueryKyaEvaluationservicelistRequest setProviderDid(String providerDid) {
        this.providerDid = providerDid;
        return this;
    }
    public String getProviderDid() {
        return this.providerDid;
    }

    public QueryKyaEvaluationservicelistRequest setPageNum(Long pageNum) {
        this.pageNum = pageNum;
        return this;
    }
    public Long getPageNum() {
        return this.pageNum;
    }

    public QueryKyaEvaluationservicelistRequest setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

}

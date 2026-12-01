// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.energytool.models;

import com.aliyun.tea.*;

public class QueryElectricDatacontentRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 数据内容ID，业务必填
    @NameInMap("content_id")
    public String contentId;

    // 市场编码，业务必填，江苏为320000
    @NameInMap("market_code")
    public String marketCode;

    // 起始时间，含边界，北京时间，与结束时间同时填写；均不填时查询最新一条
    @NameInMap("start_time")
    public String startTime;

    // 结束时间，含边界，北京时间，与起始时间跨度不超过31天
    @NameInMap("end_time")
    public String endTime;

    // 页码，从1开始，默认1，仅范围查询生效
    @NameInMap("page_no")
    public Long pageNo;

    // 每页条数，默认1000，最大1000，仅范围查询生效
    @NameInMap("page_size")
    public Long pageSize;

    public static QueryElectricDatacontentRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryElectricDatacontentRequest self = new QueryElectricDatacontentRequest();
        return TeaModel.build(map, self);
    }

    public QueryElectricDatacontentRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryElectricDatacontentRequest setContentId(String contentId) {
        this.contentId = contentId;
        return this;
    }
    public String getContentId() {
        return this.contentId;
    }

    public QueryElectricDatacontentRequest setMarketCode(String marketCode) {
        this.marketCode = marketCode;
        return this;
    }
    public String getMarketCode() {
        return this.marketCode;
    }

    public QueryElectricDatacontentRequest setStartTime(String startTime) {
        this.startTime = startTime;
        return this;
    }
    public String getStartTime() {
        return this.startTime;
    }

    public QueryElectricDatacontentRequest setEndTime(String endTime) {
        this.endTime = endTime;
        return this;
    }
    public String getEndTime() {
        return this.endTime;
    }

    public QueryElectricDatacontentRequest setPageNo(Long pageNo) {
        this.pageNo = pageNo;
        return this;
    }
    public Long getPageNo() {
        return this.pageNo;
    }

    public QueryElectricDatacontentRequest setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

}

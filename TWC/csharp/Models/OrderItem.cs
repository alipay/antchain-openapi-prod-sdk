// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 订单商品信息
    public class OrderItem : TeaModel {
        // 产品名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>戴尔电脑</para>
        /// </summary>
        [NameInMap("product_name")]
        [Validation(Required=true)]
        public string ProductName { get; set; }

        // 商品品牌
        /// <summary>
        /// <b>Example:</b>
        /// <para>戴尔</para>
        /// </summary>
        [NameInMap("commodity_brand")]
        [Validation(Required=true)]
        public string CommodityBrand { get; set; }

        // 商品版本
        /// <summary>
        /// <b>Example:</b>
        /// <para>戴尔成就3681</para>
        /// </summary>
        [NameInMap("commodity_version")]
        [Validation(Required=true)]
        public string CommodityVersion { get; set; }

        // 商品规格
        /// <summary>
        /// <b>Example:</b>
        /// <para>英特尔酷睿i3</para>
        /// </summary>
        [NameInMap("commodity_specification")]
        [Validation(Required=true)]
        public string CommoditySpecification { get; set; }

        // 商品颜色
        /// <summary>
        /// <b>Example:</b>
        /// <para>黑色</para>
        /// </summary>
        [NameInMap("commodity_color")]
        [Validation(Required=false)]
        public string CommodityColor { get; set; }

        // 商品详情
        /// <summary>
        /// <b>Example:</b>
        /// <para>戴尔电脑</para>
        /// </summary>
        [NameInMap("commodity_details")]
        [Validation(Required=false)]
        public string CommodityDetails { get; set; }

        // 商品官方价格
        /// <summary>
        /// <b>Example:</b>
        /// <para>6666.00</para>
        /// </summary>
        [NameInMap("commodity_official_price")]
        [Validation(Required=true)]
        public string CommodityOfficialPrice { get; set; }

        // 租赁物数量
        /// <summary>
        /// <b>Example:</b>
        /// <para>10</para>
        /// </summary>
        [NameInMap("lease_number")]
        [Validation(Required=true)]
        public long? LeaseNumber { get; set; }

    }

}

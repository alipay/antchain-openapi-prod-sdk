// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 供应商对应的产品详细信息
    public class SupplierProductInfo : TeaModel {
        // 产品额外信息
        /// <summary>
        /// <b>Example:</b>
        /// <para>{}</para>
        /// </summary>
        [NameInMap("extra_info")]
        [Validation(Required=false)]
        public string ExtraInfo { get; set; }

        // 产品id
        /// <summary>
        /// <b>Example:</b>
        /// <para>GS2020123</para>
        /// </summary>
        [NameInMap("product_id")]
        [Validation(Required=true)]
        public string ProductId { get; set; }

        // 电子商品唯一标识码
        /// <summary>
        /// <b>Example:</b>
        /// <para>12323,123123,234234</para>
        /// </summary>
        [NameInMap("product_imei_id")]
        [Validation(Required=true)]
        public string ProductImeiId { get; set; }

        // 产品名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>IPAD mini 2012</para>
        /// </summary>
        [NameInMap("product_name")]
        [Validation(Required=true, MaxLength=50)]
        public string ProductName { get; set; }

        // 采购产品的个数
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("product_number")]
        [Validation(Required=true)]
        public long? ProductNumber { get; set; }

        // 采购产品的价格，精确到毫厘，如12.34元表示为123400
        /// <summary>
        /// <b>Example:</b>
        /// <para>10000</para>
        /// </summary>
        [NameInMap("product_price")]
        [Validation(Required=true)]
        public long? ProductPrice { get; set; }

        // 产品版本
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("supplier_version")]
        [Validation(Required=false)]
        public string SupplierVersion { get; set; }

    }

}
